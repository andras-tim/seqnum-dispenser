# seqnum-dispenser

Hands out yearly document sequence numbers (`2026-0042`) over HTTP and logs who got which: a FastAPI + SQLite server
with a small web UI, and a tray / menu bar client for macOS and Windows (left click: a new number to the clipboard,
with a notification; right click: your latest numbers).

- A number is never issued twice, under any race; `n` restarts every year.
- English and Hungarian UI, from the OS settings.
- No authentication: the user comes in `X-Remote-User`, the machine in the request, the client in `User-Agent`.

| | |
|---|---|
| API | [docs/api.md](docs/api.md) |
| Server and client settings | [docs/configuration.md](docs/configuration.md) |
| Building, testing (`make check`) | [docs/development.md](docs/development.md) |
| Releases | [docs/release.md](docs/release.md) |
| Design and decisions | [.claude/plans/2026-12-17-seqnum-dispenser.md](.claude/plans/2026-12-17-seqnum-dispenser.md) |
