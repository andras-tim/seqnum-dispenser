# seqnum-dispenser: design

A small HTTP service that hands out document sequence numbers, and a tray / menu bar client for macOS and Windows.

## 1. Goal

- The server issues numbers and logs every issue: number, time, user, machine, client app, IP address.
- The client: left click on the tray / menu bar icon = a new number, copied to the clipboard, with a system
  notification; right click = a menu with the last 5 numbers of this user (from any machine).
- **Who asked = the OS login name** (e.g. `jdoe`): users are expected to have the same login name on every machine, so
  a user's history follows them. The machine is logged too, not filtered on.
- Load: a few requests an hour. No authentication: a flood only makes `n` longer, a faked name only mislabels a log
  row.
- **Hard requirement: a number is never issued twice, under any race.** Gaps are allowed.

## 2. Repository

```
README.md            what it is, how to run, API summary
AGENTS.md            repo rules for agents (build, test, release)
.claude/plans/       design plans, with the reasoning behind the decisions
.claude/skills/      repo skills (commit-messages)
docs/                api.md, architecture.md, client config, release steps
server/              Python package (pyproject.toml), Dockerfile, tests
clients/             one Go module: the tray app shared code
  mac/               app bundle: Info.plist, icon, notification + clipboard shim, build/sign script
  win/               icon (.ico), manifest, toast registration notes, build script
.github/workflows/   server tests + image, client builds (Windows on Linux, macOS on a macOS runner)
```

## 3. Server

### 3.1 Stack

- Python 3.13, FastAPI, uvicorn (1 worker), stdlib `sqlite3` (no ORM). `src/` layout, `pyproject.toml`, entry point
  `seqnum-server`. pytest.
- Docker: `python:3.13-slim`, non-root user, read-only root filesystem, one volume `/data` (the database).
- URL prefix: FastAPI `root_path` from `SEQNUM_ROOT_PATH` (default empty, e.g. `/seqnum` behind a path-based
  setup); the static UI uses relative URLs, so the prefix lives in one place.

### 3.2 Configuration (env)

| Variable | Default | Meaning |
|---|---|---|
| `TZ` | the process's local time | the clock the year of a number comes from |
| `SEQNUM_KEEP_OLD_YEARS` | `1` | how many earlier years' log tables stay besides the current one |
| `SEQNUM_ROOT_PATH` | empty | URL prefix |
| `SEQNUM_DB` | `/data/seqnum.sqlite3` | database file |
| `SEQNUM_FORWARDED_ALLOW_IPS` | empty | reverse proxies whose `X-Forwarded-For` is trusted |

### 3.3 Storage: SQLite

Chosen over "last index file + JSONL": the per-user history needs a filter, and SQLite gives the uniqueness
guarantee in the database itself.

**Number format:** `<year>-<n>`, the year in 4 digits, `n` padded to at least 4 (`2026-0042`, `2026-12345`). `n`
restarts at 1 every year; the year is that of the issue time in the server's local time, which the `TZ` env var sets
(default: the process's local time). A container without `TZ` runs in UTC, so a deployment sets its zone; with
`TZ=Europe/Budapest` a number at 2026-12-31 23:59 local time is `2026-...`, one a minute later `2027-0001`. The
`tzdata` PyPI package is a dependency, so a zone name works in a slim image too; `issued_at` stays UTC.

**One log table per year** (`issued_2026`, `issued_2027`, ...), so a year's log is dropped whole:

```sql
CREATE TABLE counter (
  year        INTEGER PRIMARY KEY,                -- one row per year, never deleted
  last        INTEGER NOT NULL                    -- the last n issued in that year
);
CREATE TABLE issued_2026 (                        -- created at the first issue of the year
  n           INTEGER PRIMARY KEY,                -- the year's sequence number, issue order
  issued_at   TEXT    NOT NULL,                   -- UTC, ISO 8601
  username    TEXT    NOT NULL,                   -- OS login name, e.g. jdoe
  host        TEXT    NOT NULL,                   -- reported machine, e.g. pc1
  user_agent  TEXT,                               -- the User-Agent header, e.g. seqnum-tray/1.0.0 (macOS 15.5; arm64)
  remote_addr TEXT    NOT NULL,                   -- the client's IP, e.g. to tell a local network from a VPN range
  request_id  TEXT    UNIQUE,                     -- the Idempotency-Key header, makes a retry safe
  meta        TEXT    NOT NULL DEFAULT '{}'       -- JSON, room for later fields
);
CREATE INDEX issued_2026_username ON issued_2026 (username, n DESC);
```

- **Issue = one `BEGIN IMMEDIATE` transaction** (it takes SQLite's write lock first, so writers queue up):
  1. `CREATE TABLE IF NOT EXISTS issued_<year> ...` (+ its index): the year's first issue creates it.
  2. `INSERT INTO counter (year, last) VALUES (:year, 1) ON CONFLICT (year) DO UPDATE SET last = last + 1
     RETURNING last` -> `n`; a new year starts its own row at 1.
  3. `INSERT INTO issued_<year> (n, ...) VALUES (:n, ...)`, then `COMMIT`.
- **Why it cannot repeat:** the counter only moves up and is not derived from the log, so neither a dropped year table
  nor a deleted row frees a number; the `counter` rows are never deleted, so even a server clock set back into an
  already dropped year continues that year's counter. The primary key `n` is the second, independent guard: a
  duplicate would fail the transaction instead of reaching a document. It holds with more workers or processes too;
  no application lock.
- **Retention:** besides the current year's table `SEQNUM_KEEP_OLD_YEARS` earlier ones stay, older `issued_<year>`
  tables are dropped (default `1`: the current and the previous year remain; `0`: only the current). Checked at start
  and in the transaction that creates a new year's table; the current year comes from the same `TZ` clock. A drop is
  followed by a `VACUUM` outside the transaction.
- `history` reads a `UNION ALL` over the existing year tables, ordered `year DESC, n DESC` (= newest first).
- `journal_mode=WAL`, `synchronous=FULL` (a number is on disk before the response leaves), `busy_timeout=5000`.
- One connection per request (sync endpoints run in FastAPI's thread pool).
- Schema version in `PRAGMA user_version`, migrations as a small ordered list in code.
- **Import of an existing counter:** a CLI command, `seqnum-server import-counter <year> <last>`: sets
  `counter (year, last)` and writes one `issued_<year>` row for it with `username = 'import'`; the next issue is
  `last + 1`. Refuses when the year already has issues above `last`.
- **Retry safety:** the client sends a fresh `Idempotency-Key` header (UUID) per click; a repeat of the same key
  returns the already issued row (looked up in the kept year tables) instead of a new number. A lost response then
  costs no number, and a retry cannot get two.
- Backup: the database is live; a backup reads a `sqlite3 .backup` copy, not the WAL files (`docs/` shows the
  command).

### 3.4 API

| Method | Path | Answer |
|---|---|---|
| `POST` | `/api/new` | headers `X-Remote-User: jdoe`, `Idempotency-Key: <uuid>`, body `{"host": "pc1"}` -> `201 {"number": "2026-0042", "year", "n", "issued_at", "username", "host", "remote_addr"}` |
| `GET` | `/api/history?page=1&size=20` | everyone, newest first: `{"items": [...], "page", "size", "total"}`; `size` max 100 |
| `GET` | `/api/history/{username}?page=1&size=20` | the same, filtered on `username`; the tray asks `size=5` |
| `GET` | `/api/health` | `200` when the database answers (Docker healthcheck) |
| `GET` | `/` | static UI |

- `number`: the formatted number as it goes into documents; history items carry the same fields.
- **Who asked: `X-Remote-User`**, the header an authenticating reverse proxy (e.g. Apache with Kerberos) passes to
  its backend. The server stores it unchecked; if such a proxy comes in front later, it fills the same header and
  the server needs no change (the proxy must then drop a client-sent one). No user whitelist: any name of the allowed
  characters is accepted, but never an empty one. Missing, empty or only whitespace -> `400`, never a `401` (a
  browser would pop up a login dialog).
- **Retry key: `Idempotency-Key`** (IETF httpapi draft), optional; without it every `POST` is a new number.
- `X-Remote-User`, `host`: required, 1-64 chars of `[A-Za-z0-9._-]`; an empty `host` is a `422`, like any other
  invalid value.
- **`remote_addr` is the real client IP:** with a reverse proxy in front, taken from `X-Forwarded-For` only when the
  request comes from an address in `SEQNUM_FORWARDED_ALLOW_IPS` (uvicorn `--forwarded-allow-ips`), never from any
  client.
- **Which client asked:** the `User-Agent` header, as browsers send it, stored as is (max 256 chars). Own clients fill
  it in one format, `seqnum-<client>/<version> (<OS> <version>; <arch>)`: the tray app
  `seqnum-tray/1.0.0 (macOS 15.5; arm64)`, a Word macro calling the API e.g. `seqnum-word/2.0 (Windows 10; x64)`; a
  browser sends its own.
- FastAPI's `/docs` stays on.

### 3.5 Static UI

- One `index.html` + one `.js` + one `.css`, no framework, no build step, no CDN.
- A table (number, time in local time, user, machine, IP address, client from the `User-Agent`), newest first, 20 a
  page, pager. A click on a user name filters to it (`/api/history/{username}`), with a link back to "everyone".
- System font, light/dark via `prefers-color-scheme`, zebra rows, sticky header.

### 3.6 Tests

- API behaviour per endpoint, pagination edges, validation.
- **Race test:** N threads x M `POST`s against one database (and two processes against one file): all numbers
  unique, `n` is contiguous, the count of rows = the count of answers.
- Year change: a fake clock at 23:59:59 / 00:00:00 on Dec 31, with `TZ=Europe/Budapest` and without `TZ`, `n`
  restarts at 1, the old year's counter stays.
- Retention: with `SEQNUM_KEEP_OLD_YEARS` 1 and tables for 3 years, the oldest is dropped at the first issue of the
  new year, its `counter` row stays; `0` keeps only the current year.
- An `Idempotency-Key` repeat returns the same number.
- A `POST` without `X-Remote-User`, or with an empty or whitespace-only one, gets a `400` and issues no number.
- `import-counter`: the next issue is `last + 1`; a lower `last` than an issued `n` is refused.

## 4. Client: one codebase for both OS

### 4.1 Choice: Go + `fyne.io/systray`

- One Go module for both. The tray icon and its menu are drawn by the OS itself (`NSStatusItem` + `NSMenu` on macOS,
  `Shell_NotifyIcon` + a Win32 popup menu on Windows), so it looks native on both.
- Left and right click are separate: `systray.SetOnTapped` (left) runs the "new number" action; with no secondary
  handler a right click opens the menu (read in v1.12.2: `systray_darwin.m` `leftMouseClicked`/`rightMouseUp`,
  `systray_windows.go` `WM_LBUTTONUP`/`WM_RBUTTONUP`).
- The menu cannot wait for HTTP while it opens, so the client keeps the "my last 5" items current: at start, after
  each new number, and every few minutes. The list changes only by the user's own clicks; one made on another machine
  shows up at the next refresh.
  Menu: the last 5 (`2026-0042  10:42`, a click copies it again), a separator, "Open history" (the web UI), "Quit".
- Notifications and clipboard are per-OS code in the same module (`_darwin.go` / `_windows.go`):
  - macOS: a small cgo/Objective-C shim, `UNUserNotificationCenter` (needs a real `.app` bundle with a bundle id,
    `LSUIElement` = no Dock icon; ad-hoc signing is enough) and `NSPasteboard`.
  - Windows: a toast notification (WinRT, e.g. `go-toast`), which needs an AppUserModelID on a Start menu shortcut
    (the installer or deploy creates it); clipboard through `golang.design/x/clipboard` or plain Win32 calls.
- Build: Windows cross-compiles from Linux (`GOOS=windows`, no cgo); macOS builds on a macOS runner (cgo), both
  architectures joined with `lipo`, ad-hoc signed, zipped, attached to a GitHub release.
- Error handling: no automatic retry of a `POST` without the same `Idempotency-Key`; on a failure a notification "No
  new number: <reason>", the icon shows a short error state.

### 4.2 Rejected

- A Swift + AppKit menu bar app: Swift runs on Windows, but AppKit does not, so the Windows UI would be a rewrite.
- Two native apps (Swift on macOS, PowerShell or C# on Windows): native, but two codebases for one tiny feature.
- Python on every host (the simplest if it works): `pystray` cannot do it on macOS. Read in its
  `_darwin.py`: `HAS_DEFAULT_ACTION = False` (a left click only opens the menu, no separate action) and notifications
  through `osascript display notification` (they show up as Script Editor's). A real macOS client in Python means
  PyObjC (`NSStatusItem`, `UNUserNotificationCenter`) inside a py2app bundle, i.e. a second, macOS-only codebase
  next to the Windows one, plus a Python runtime on every Windows host: more moving parts than one Go binary per OS.
- Electron / Tauri: a browser engine for one menu; Tauri's tray would do, but a WebView UI is not needed.

### 4.3 Settings (no UI)

| Setting | Default | Source |
|---|---|---|
| `server_url` | none: required | the config file, written by the deployment |
| `host` | the OS host name | the config file can override (e.g. a deployment's own host names) |
| `username` | the OS login name of the running session | not configurable: macOS `NSUserName()`, Windows `%USERNAME%` |

Config file: macOS `/Library/Application Support/seqnum-dispenser/config.json`, Windows
`%ProgramData%\seqnum-dispenser\config.json`. Without `server_url` the client starts in the error state and says so.

## 5. Flow

```mermaid
sequenceDiagram
  participant U as User
  participant T as Tray app
  participant S as Server
  participant D as SQLite
  U->>T: left click
  T->>S: POST /api/new {host}, X-Remote-User, Idempotency-Key, User-Agent
  S->>D: BEGIN IMMEDIATE, counter +1, INSERT issued_2026, COMMIT
  D-->>S: 2026, 42
  S-->>T: 201 {number: 2026-0042, year, n}
  T->>T: copy to clipboard, notification "Next number: 2026-0042, copied"
  T->>S: GET /api/history/{username}?size=5 (menu refresh)
```

## 6. Steps

1. Repo skeleton: README, AGENTS.md, docs, CI.
2. Server: package, SQLite layer, API, static UI, tests incl. the race test, Dockerfile.
3. Client: Go tray app, Windows build first (cross-compile, quick to try by hand), then the macOS bundle and its
   notification shim.

## 7. Later ideas

- An eye-candy chart in the web UI from the `counter` rows (numbers issued per year), which are never deleted; e.g.
  a `GET /api/years` endpoint.

## 8. Implementation notes (2026-12-17)

What changed against the design while building it, and why:

- **Python 3.14, hatchling:** checked by ruff, black, ty and pytest;
  setuptools in a 3.14 venv failed on the removed stdlib `distutils`, hatchling needs no workaround. The test client
  uses `httpx2` (Starlette deprecates `httpx` for its TestClient).
- **`SEQNUM_ROOT_PATH` mounts the app** under the prefix instead of only labelling it (FastAPI `root_path`), so the
  container works at `/seqnum/` with or without a reverse proxy; `/` and the bare prefix redirect.
- **Web UI checks:** eslint, prettier, html-validate (with its prettier preset) as dev tools in `server/package.json`;
  the page helpers live in `static/lib.js` so `node --test` covers them without a browser. No e2e test of the page.
- **Client:**
  - Windows toasts with `go-toast` v2 (WinRT; it registers the AppUserModelID under HKCU itself, so no Start menu
    shortcut is needed); its PowerShell fallback is left out (the app pushes the toast XML through `wintoast`
    itself). The clipboard is plain Win32, no library.
  - The icon (a take-a-number ticket, traced from a photo of one; a plain `#` came too close to the Slack logo;
    white on a red disc, since a red ticket alone, with a dark red or semi-transparent outline, was hard to
    recognize in the tray)
    comes from SVG masters in `assets/logo/`, rendered by a pure Go renderer (oksvg, its own module
    under `clients/tools/genicons`, so the Go 1.20 build does not need it) into committed PNG files: the tray,
    the notifications, the app icons and the web favicon share one source. Drawing it in Go code (the first version)
    kept the repo free of binary files, but every new user of the logo (the favicon, the notification popup) would
    have needed its own drawing code. The PNG files are committed rather than built, so the builds need no renderer and
    a review shows the rendered result; `icons-check` keeps them in step with the masters.
  - The tray shows the bare ticket in the tray's own colors, not the OS theme's: a template image on macOS; on Windows
    white or black by the taskbar's color: the high contrast window background, else the accent color when it is shown
    on the taskbar (`ColorPrevalence`, `StartColorMenu`), else `SystemUsesLightTheme` (the taskbar; `AppsUseLightTheme`
    is the apps'), watched with `RegNotifyChangeKeyValue`. The accent keys are not documented by Microsoft (community
    sources only), so they need a check on a real Windows 11 before the rollout. On Linux a symbolic icon by name
    (`IconThemePath` + `IconName`), which KDE Plasma and GNOME recolor to the panel. The desktop portal's color scheme
    describes the apps, not the panel (a dark panel on a light theme is common), so it only picks the pixmap for hosts
    that load no icon names. fyne/systray v1.12.2 has the two properties fixed to "" and garbles semi-transparent pixmap
    pixels; its master has both fixed (`SetIconName`, `SetIconThemePath`, the NRGBA pixmap), so the client takes that
    commit, tagged `v1.12.2-dras.1` on the `andras-tim/systray` fork, until the next release.
  - One retry with the same `Idempotency-Key` on a network error or a 5xx: it cannot get a second number.
  - A CLI mode (`-new`, `-history`) for scripts and for the smoke test against the real server.
- **Go toolchain:** the latest Go release (`go` in `clients/go.mod`, CI takes its newest patch) for every build but
  the macOS 10.13 one, which needs Go 1.20 (`go.legacy.mod`). Go 1.27 needs macOS 13: every Mac but the 10.13 ones
  runs 13 or later, and those take the legacy build. `clients/scripts/go.sh` uses the `golang` Docker image when the
  local Go is older.
- **Not tested automatically:** the tray menu itself and the OS notifications; the release workflow builds the macOS
  bundle and runs its binary's CLI mode on a macOS runner.
- **CI builds no package:** a branch push runs the Linux checks only (format, lint, tests, the Linux and Windows
  compile, the smoke test); the Windows and macOS packages and the Mac-only checks run once, in the release workflow
  of a tag. A release used to build every package three times (the master push, the tag push in CI, the release).
