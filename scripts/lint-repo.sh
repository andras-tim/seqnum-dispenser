#!/bin/sh
# Repo-wide static analysis: shellcheck on every shell script, actionlint on the workflows.
# Uses the local tools when installed, otherwise their Docker images.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
scripts=$(git ls-files '*.sh')
if command -v shellcheck >/dev/null 2>&1; then
    # shellcheck disable=SC2086 # one path per word
    shellcheck $scripts
else
    # shellcheck disable=SC2086
    docker run --rm -v "$root":/mnt -w /mnt koalaman/shellcheck:v0.12.0 $scripts
fi
if command -v actionlint >/dev/null 2>&1; then
    actionlint
else
    docker run --rm -v "$root":/repo -w /repo rhysd/actionlint:1.7.12 -color
fi
echo "lint-repo: OK"
