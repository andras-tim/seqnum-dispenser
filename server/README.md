# seqnum-dispenser server

FastAPI + SQLite service and its static web UI. See the repo's `docs/` for the API and the configuration.

```sh
make check          # lint, format check, typecheck, tests (Python and the web UI)
make image smoke    # build the Docker image and check that it issues a number
```
