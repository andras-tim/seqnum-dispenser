#!/bin/sh
# Run the Go toolchain: the local one if it is new enough, otherwise the golang Docker image (same command line).
#   go.sh <go args>          go
#   go.sh gofmt <args>       gofmt
#   go.sh exec <cmd> <args>  any command with that toolchain on PATH (e.g. sh -c '...')
set -eu
mode=go
case "${1:-}" in
    gofmt | exec)
        mode="$1"
        shift
        ;;
esac
want=$(sed -n 's/^go \([0-9]*\.[0-9]*\).*/\1/p' "$(dirname "$0")/../go.mod")
image="golang:${GO_DOCKER_VERSION:-1.26}"
if command -v go >/dev/null 2>&1; then
    have=$(go env GOVERSION 2>/dev/null | sed 's/^go\([0-9]*\.[0-9]*\).*/\1/')
    if [ -n "$have" ] && [ "$(printf '%s\n%s\n' "$want" "$have" | sort -V | head -n1)" = "$want" ]; then
        case "$mode" in
            exec) exec "$@" ;;
            *) exec "$(go env GOROOT)/bin/$mode" "$@" ;;
        esac
    fi
fi
root=$(cd "$(dirname "$0")/../.." && pwd)
rel=$(pwd | sed "s|^$root||")
if [ "$mode" != exec ]; then
    set -- "$mode" "$@"
fi
exec docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e USER -e GOCACHE=/go/cache -e GOMODCACHE=/go/mod \
    -e GOOS -e GOARCH -e CGO_ENABLED -e GOFLAGS -e GOBIN \
    -v seqnum-dispenser-go:/go -v "$root":/src -w "/src$rel" "$image" "$@"
