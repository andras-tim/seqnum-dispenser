#!/bin/sh
# Create the GitHub release of an annotated tag: its message is the changelog, ASSETS_DIR holds the files.
set -eu
tag="$1"
assets="$2"
if [ "$(git cat-file -t "$tag")" != tag ]; then
    echo "release-publish: $tag is not an annotated tag" >&2
    exit 1
fi
notes=$(mktemp)
trap 'rm -f "$notes"' EXIT
git tag -l --format='%(contents:body)' "$tag" >"$notes"
title=$(git tag -l --format='%(contents:subject)' "$tag")
set --
for f in "$assets"/*; do
    [ -f "$f" ] && set -- "$@" "$f"
done
gh release create "$tag" --verify-tag --title "${title:-$tag}" --notes-file "$notes" "$@"
