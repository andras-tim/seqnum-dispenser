# Configuration

## Server (environment)

| Variable | Default | Meaning |
|---|---|---|
| `TZ` | the process's local time (UTC in a container) | the clock the year of a number comes from |
| `SEQNUM_KEEP_OLD_YEARS` | `1` | earlier years' logs kept besides the current one; older ones are dropped, the yearly counters stay |
| `SEQNUM_ROOT_PATH` | empty | URL prefix the app is served under, e.g. `/seqnum`; `/` redirects there |
| `SEQNUM_DB` | `/data/seqnum.sqlite3` | the database file |
| `SEQNUM_FORWARDED_ALLOW_IPS` | empty | reverse proxies whose `X-Forwarded-For` is trusted (comma-separated) |

```sh
docker run -d --name seqnum -p 8000:8000 -v seqnum-data:/data \
  -e TZ=Europe/Budapest -e SEQNUM_ROOT_PATH=/seqnum \
  ghcr.io/andras-tim/seqnum-dispenser/server:latest
```

The container runs as a non-root user (uid 10001) and works with a read-only root filesystem; `/data` must be
writable for it.

### Continuing an existing counter

```sh
docker exec seqnum seqnum-server import-counter 2026 1234   # the next number is 2026-1235
```

It refuses a `last` below a number already issued in that year.

### Backup

The database runs in WAL mode: back up a consistent copy, not the live files.

```sh
docker exec seqnum python -c "import sqlite3; s = sqlite3.connect('/data/seqnum.sqlite3'); d = sqlite3.connect('/data/backup.sqlite3'); s.backup(d)"
```

## Tray client (config file)

| OS | File |
|---|---|
| macOS | `/Library/Application Support/seqnum-dispenser/config.json` |
| Windows | `%ProgramData%\seqnum-dispenser\config.json` |
| Linux (development) | `$XDG_CONFIG_HOME/seqnum-dispenser/config.json` |

```json
{"server_url": "http://server.example/seqnum/", "host": "pc1"}
```

- `server_url` is required; without it the app starts in an error state and says so in its menu.
- `host` defaults to the OS host name. Both names are cut to the characters the server accepts.
- The user is always the OS login name of the session (`DOMAIN\` stripped on Windows); it is not configurable.
- `-config <file>` or `SEQNUM_CONFIG` points to another file.
- CLI mode for scripts: `seqnum-tray -new` prints a new number, `seqnum-tray -history` the user's latest ones.
