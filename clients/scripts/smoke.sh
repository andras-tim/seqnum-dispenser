#!/bin/sh
# Smoke test of the client binary's CLI mode against the real server: issue, retry-free second issue, history.
set -eu
bin="$1"
here=$(cd "$(dirname "$0")" && pwd)
server_bin="$here/../../server/.venv/bin/seqnum-server"
[ -x "$server_bin" ] || { echo "smoke: run 'make -C server setup' first" >&2; exit 1; }
work=$(mktemp -d)
port=$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')
SEQNUM_DB="$work/db.sqlite3" TZ=Europe/Budapest SEQNUM_ROOT_PATH=/seqnum \
    "$server_bin" serve --host 127.0.0.1 --port "$port" >"$work/server.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null; rm -rf "$work"' EXIT
i=0
until curl -fsS "http://127.0.0.1:$port/seqnum/api/health" >/dev/null 2>&1; do
    i=$((i + 1))
    if [ "$i" -ge 50 ]; then
        cat "$work/server.log"
        echo "smoke: the server did not come up" >&2
        exit 1
    fi
    sleep 0.2
done
printf '{"server_url": "http://127.0.0.1:%s/seqnum/", "host": "smoke-host"}\n' "$port" >"$work/config.json"
year=$(TZ=Europe/Budapest date +%Y)
first=$("$bin" -config "$work/config.json" -new)
second=$("$bin" -config "$work/config.json" -new)
[ "$first" = "$year-0001" ] || { echo "smoke: first number $first" >&2; exit 1; }
[ "$second" = "$year-0002" ] || { echo "smoke: second number $second" >&2; exit 1; }
history=$("$bin" -config "$work/config.json" -history)
echo "$history" | head -n1 | grep -q "^$year-0002 " || { echo "smoke: history: $history" >&2; exit 1; }
agent=$(curl -fsS "http://127.0.0.1:$port/seqnum/api/history" | python3 -c 'import json,sys; print(json.load(sys.stdin)["items"][0]["user_agent"])')
echo "$agent" | grep -q '^seqnum-tray/' || { echo "smoke: user agent $agent" >&2; exit 1; }
# a missing config is a clean error, not a crash
if "$bin" -config "$work/none.json" -new 2>/dev/null; then echo "smoke: missing config passed" >&2; exit 1; fi
echo "smoke: client issued $first and $second, history and user agent OK"
