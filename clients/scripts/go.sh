#!/bin/sh
# Run the Go toolchain: the local one if it is new enough, otherwise the golang Docker image (same command line).
#   go.sh <go args>          go
#   go.sh gofmt <args>       gofmt
#   go.sh exec <cmd> <args>  any command with that toolchain on PATH (e.g. sh -c '...')
# GO_VERSION=1.20 asks for exactly that minor version (the macOS 10.13 build), local or in Docker.
set -eu
mode=go
case "${1:-}" in
    gofmt | exec)
        mode="$1"
        shift
        ;;
esac
want=$(sed -n 's/^go \([0-9]*\.[0-9]*\).*/\1/p' "$(dirname "$0")/../go.mod")
image="golang:${GO_VERSION:-${GO_DOCKER_VERSION:-$want}}"
if command -v go >/dev/null 2>&1; then
    have=$(go env GOVERSION 2>/dev/null | sed 's/^go\([0-9]*\.[0-9]*\).*/\1/')
    if [ -n "${GO_VERSION:-}" ]; then
        ok=$([ "$have" = "$GO_VERSION" ] && echo yes || echo no)
    else
        ok=$([ -n "$have" ] && [ "$(printf '%s\n%s\n' "$want" "$have" | sort -V | head -n1)" = "$want" ] && echo yes || echo no)
    fi
    if [ "$ok" = yes ]; then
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
