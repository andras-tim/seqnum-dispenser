#!/bin/sh
# A release tag vX.Y.Z matches the server package version.
set -eu
tag="$1"
case "$tag" in
    v[0-9]*.[0-9]*.[0-9]*) ;;
    *) echo "release-check: '$tag' is not vX.Y.Z" >&2; exit 1 ;;
esac
version=$(sed -n 's/^version = "\(.*\)"/\1/p' "$(dirname "$0")/../server/pyproject.toml")
if [ "v$version" != "$tag" ]; then
    echo "release-check: tag $tag, but server/pyproject.toml has $version" >&2
    exit 1
fi
echo "release-check: $tag OK"
