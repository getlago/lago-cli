#!/bin/sh
# Fails when the operation manifests break a command of the manifests at a git ref:
# a removed command or flag, changed arguments, a flag that changed type or became
# required. Usage: scripts/check-compat.sh <ref>, such as origin/main. The manifests are
# read at the merge base of <ref> and HEAD, so a command added on <ref> after the branch
# started is not reported as removed.
set -eu

base=${1:?usage: scripts/check-compat.sh <git ref>}
repo_dir=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"
base_commit=$(git merge-base "$base" HEAD)
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

failed=0
for manifest in spec/operations.json spec/operations-v2.json; do
  baseline="$tmp_dir/$(basename "$manifest")"
  if ! git show "$base_commit:$manifest" > "$baseline" 2>/dev/null; then
    echo "$manifest: not on $base, nothing to compare"
    continue
  fi
  go run ./internal/gen -compat -baseline "$baseline" -manifest "$manifest" || failed=1
done
exit "$failed"
