#!/bin/sh
# Checks that the operation manifests break no command of the manifests at a git ref:
# a removed command or flag, another endpoint, another number of arguments, a request
# body that became required, a flag that changed type, destination or repetition, or a
# flag that became required. Usage: scripts/check-compat.sh <ref>, such as origin/main.
# The manifests are read at the merge base of <ref> and HEAD, so a command added on <ref>
# after the branch started is not reported as removed.
#
# Exit status: 0 when nothing breaks, 2 when a manifest has breaking changes and the
# check otherwise ran, 1 when the check could not run (git or build failure).
set -eu

base=${1:?usage: scripts/check-compat.sh <git ref>}
repo_dir=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"
base_commit=$(git merge-base "$base" HEAD) || exit 1
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

# A built binary keeps the exit status of the comparison: `go run` turns every failure
# into status 1.
go build -o "$tmp_dir/gen" ./internal/gen || exit 1

broken=0
for manifest in spec/operations.json spec/operations-v2.json; do
  baseline="$tmp_dir/$(basename "$manifest")"
  on_base=$(git ls-tree --name-only "$base_commit" -- "$manifest") || exit 1
  if [ -z "$on_base" ]; then
    echo "$manifest: not on $base, nothing to compare"
    continue
  fi
  git show "$base_commit:$manifest" > "$baseline" || exit 1
  status=0
  "$tmp_dir/gen" -compat -baseline "$baseline" -manifest "$manifest" || status=$?
  case "$status" in
    0) ;;
    2) broken=1 ;;
    *) exit 1 ;;
  esac
done
if [ "$broken" -eq 1 ]; then
  exit 2
fi
