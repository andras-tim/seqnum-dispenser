# API

All paths are under the server's URL prefix (`SEQNUM_ROOT_PATH`, e.g. `/seqnum`). The interactive OpenAPI page is
at `<prefix>/docs`.

## POST /api/new

Issues the next number.

| Part | Value |
|---|---|
| `X-Remote-User` header | required: the user, 1-64 chars of `A-Z a-z 0-9 . _ -` |
| `Idempotency-Key` header | optional, up to 128 chars: the same key returns the same number again |
| `User-Agent` header | stored as is (256 chars kept): which client asked |
| body | `{"host": "pc1"}`: the requesting machine, same character set as the user |

```sh
curl -X POST http://server.example/seqnum/api/new \
  -H 'X-Remote-User: jdoe' -H "Idempotency-Key: $(uuidgen)" \
  -H 'Content-Type: application/json' -d '{"host": "pc1"}'
```

| Status | Meaning |
|---|---|
| `201` | a new number |
| `200` | an earlier issue with the same `Idempotency-Key`: the same number again |
| `400` | `X-Remote-User` missing, empty or only whitespace; nothing issued |
| `422` | an invalid user or host |

```json
{
  "number": "2026-0042",
  "year": 2026,
  "n": 42,
  "issued_at": "2026-12-17T09:42:00Z",
  "username": "jdoe",
  "host": "pc1",
  "remote_addr": "192.0.2.10",
  "user_agent": "seqnum-tray/0.1.0 (macOS 15.5; arm64)"
}
```

- `number` is `<year>-<n>`, `n` padded to at least 4 digits; `n` restarts at 1 every year (the server's `TZ`).
- `issued_at` is UTC.
- `remote_addr` is the client's address; behind a reverse proxy listed in `SEQNUM_FORWARDED_ALLOW_IPS`, the one
  from its `X-Forwarded-For`.

A number is never issued twice. Gaps are possible (a request that fails after the commit).

## GET /api/history

Everyone's numbers, newest first. Query: `page` (from 1), `size` (1-100, default 20), `sort`: a column (`number`,
`time`, `user`, `host`, `ip`, `client`), with `-` in front for descending; default `-number`. Equal values keep the
newest first.

```json
{"items": [{"number": "2026-0042", "...": "..."}], "page": 1, "size": 20, "total": 42}
```

## GET /api/history/{username}

The same, only the numbers of `username`.

## GET /api/health

`{"status": "ok", "version": "0.1.0"}` when the database answers.

## Web UI

`<prefix>/`: the history table; `?user=jdoe` filters, `&page=2` pages, `&sort=user` sorts (a click on a column
header), `&lang=hu` overrides the browser's language (the links of the page keep it). Today's times are relative ("12 seconds ago", "5 minutes ago"), older ones ISO 8601; the exact time is in
the tooltip.
