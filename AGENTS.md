# seqnum-dispenser - agent instructions

## Repo overview

A small HTTP service (FastAPI + SQLite) that hands out yearly document sequence numbers (`2026-0042`) and logs who
got which, plus a tray / menu bar client (Go) for macOS and Windows.

The repo is self-contained: its code, plans, decisions and agent notes all live here.

```
.claude/plans/       design plans, with the reasoning behind the decisions
.claude/skills/      repo skills
assets/logo/         the logo masters (SVG); every icon and the favicon are rendered from them
docs/                api, configuration, development (make targets), release
server/              Python package (pyproject.toml), static web UI, Dockerfile, tests, web-tests
clients/             Go module of the tray app; mac/ and win/ hold the per-OS packaging
scripts/             repo-wide lint and release helpers
```

Start with [.claude/plans/2026-12-17-seqnum-dispenser.md](.claude/plans/2026-12-17-seqnum-dispenser.md).

## Hard rule

A number is never issued twice, under any race. Every change to the storage or the issue path keeps the race test
(`server/tests`) green and passing against two processes on one database file.

## Platform code

The client calls the OS through its libraries and APIs (cgo with AppKit on macOS, Win32 and WinRT on Windows,
D-Bus and X11 on Linux), never through a command line tool: a tool may be missing, differ per OS version, or open a
console window. A dependency that shells out is called around that path (as the go-toast PowerShell fallback).

## Translations

The UIs speak English and Hungarian, picked from the OS settings (the web UI from the browser's languages, which follow
the OS by default). The texts are flat i18next-style JSON files, `{{name}}` placeholders, one per language:
`server/src/seqnum_dispenser/static/lang/` and `clients/internal/i18n/lang/`; each `lang/<lang>.json` is written in its
own language, UTF-8. `en.json` is the fallback, and both `en.json` and `hu.json` are always complete: a new text goes
into both in the same commit (the tests check the keys and the placeholders).

## Logo

`assets/logo/*.svg` is the only source of the icons: `template` (the macOS menu bar), `color` (the tray, the
notifications, the app icons, the favicon) and `error` (the tray after a failed request). After a change to a master,
`make icons` renders the PNG files (and copies the favicon SVG), committed with the masters in one commit;
`make check` fails on a stale one. oksvg supports a subset of SVG: plain paths, lines and shapes with
fill and stroke attributes, no text, filters or CSS.

## Running

- `make` is the single entry point, locally and in CI; workflows under `.github/workflows/` call only `make`
  targets, never a tool directly. Targets and toolchains: [docs/development.md](docs/development.md).
- `make check` before every commit that touches code; `make smoke` when the server, the API or the client changes.
- Everything `make` runs is local and safe to run freely (tests, builds, Docker images tagged `:dev`). A push, a tag
  or a release, and `make image-push` / `release-publish`, need the owner's explicit request.
- The macOS client (cgo, AppKit) builds and runs only on a Mac: CI's macOS job is its check. Local Go older than
  `clients/go.mod` falls back to the `golang` Docker image by itself.
- Releases: [docs/release.md](docs/release.md), only when the owner asks.

## Commit conventions

See the `commit-messages` skill: `<area>: Subject`, brief bullet-list bodies, referencing the patch a fix regresses.
No `Co-Authored-By` or similar trailers.

**Consolidate before every push:** fold each fixup and follow-up into the commit it fixes or extends (a step a later
commit replaces goes too), so the pushed history holds one commit per topic and component. A fold into an already
pushed commit needs a force push: ask the owner first.

## Docs

A README states what is, this file and the skills state what to do. Plans (what will or might happen, with the
reasoning) live in `.claude/plans/YYYY-MM-DD-title.md` and stay after they are applied.

Knowledge about working in this repo (a correction, a "remember" / "emlékezz", a rule for runs, commits or docs) goes
into this file or the repo's `.claude/skills/` in the same turn, never into Claude's private memory: memory is not
versioned, and other sessions and agents do not see it.
