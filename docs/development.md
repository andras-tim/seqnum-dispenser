# Development

Every tool runs through `make`, locally and in CI: the top-level targets run each component's target.

| Target | What it runs |
|---|---|
| `make setup` | the server's `.venv` (Python 3.14) and `node_modules` (web UI dev tools) |
| `make check` | everything below except `smoke`, plus the clients' Go 1.20 build check (`check-legacy`) |
| `make lint` | shellcheck + actionlint; ruff, eslint, html-validate; go vet + staticcheck (host and Windows) |
| `make format` / `format-check` | black + ruff isort, prettier; gofmt |
| `make typecheck` | ty |
| `make test` | pytest, `node --test` (web helpers), `go test` |
| `make smoke` | the server's Docker image issues a number; the client binary (CLI mode) against the real server |
| `make build` | the client for Linux (development) and Windows |
| `make icons` | renders `assets/logo/*.svg` into the committed icon files (`clients/tools/genicons`) |

Per component: `make -C server <target>`, `make -C clients <target>`. `make -C clients dist-mac`, `dist-mac-legacy` and
their `smoke-` targets run on a Mac only (cgo with AppKit); CI builds and tests them on a macOS runner.

## Toolchains

- Server: Python 3.14, Node.js 24 for the web UI's dev tools only (the UI itself has no dependencies).
- Clients: Go as `clients/go.mod` says. `clients/scripts/go.sh` runs the local `go` when it is new enough, otherwise
  the same command in the `golang` Docker image (a volume keeps its caches); Docker also runs shellcheck and actionlint
  when they are not installed.

## Tests

- Server: the API, the storage (year change, retention, import, schema guard), and the race tests: threads and
  processes issuing at once never get the same number and `n` stays contiguous.
- Web UI: the pure helpers in `static/lib.js` (query parsing, paging, time formatting, language choice), and that
  every language has every key and placeholder of `lang/en.json`.
- Client: the API client against `httptest`, config, the texts (every language has every key and placeholder), the tray controller with fakes (copy, notify, retry with the same
  key, busy guard), the icons (every style and size, the .ico encoder) and that they are
  up to date with `assets/logo` (`icons-check`). The tray menu and the OS notifications are not tested automatically; the smoke
  test runs the real binary's CLI mode against the real server.
