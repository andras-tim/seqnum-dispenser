#!/bin/sh
# Start the image on a throwaway volume, issue one number, check the history, remove the container.
set -eu
image="$1"
name="seqnum-smoke-$$"
docker run -d --name "$name" -p 127.0.0.1::8000 -e TZ=Europe/Budapest --read-only --tmpfs /tmp "$image" >/dev/null
trap 'docker rm -f "$name" >/dev/null' EXIT
port=$(docker port "$name" 8000 | head -n1 | sed 's/.*://')
url="http://127.0.0.1:$port"
i=0
until curl -fsS "$url/api/health" >/dev/null 2>&1; do
    i=$((i + 1))
    if [ "$i" -ge 30 ]; then
        docker logs "$name"
        echo "smoke: the server did not come up" >&2
        exit 1
    fi
    sleep 1
done
number=$(curl -fsS -X POST "$url/api/new" -H 'X-Remote-User: smoke' -H 'Content-Type: application/json' \
    -d '{"host": "smoke"}' | python3 -c 'import json,sys; print(json.load(sys.stdin)["number"])')
total=$(curl -fsS "$url/api/history/smoke" | python3 -c 'import json,sys; print(json.load(sys.stdin)["total"])')
curl -fsS "$url/" | grep -q '<table>'
[ "$total" = 1 ] || { echo "smoke: history total $total, expected 1" >&2; exit 1; }
echo "smoke: issued $number"
