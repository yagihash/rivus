#!/usr/bin/env bash
# The job pages. Usage: scripts/ci/history-check.sh <history.jsonl> <parent commit>
# The history.jsonl that the workflow fetched from the published site may be older than the last deployment (GitHub Pages is cached for about
# 10 minutes, and the cache ignores a query string). Says by `::warning::` when it has no line for the parent of this push (the previous commit
# of main), because then the line of the commits in between is lost. It never fails for that: the first run, or a parent that was not
# measured, has no such line and is right. A parent of all zeros (a new branch) is not checked.
source "$(dirname "$0")/lib.sh"
file=${1:?usage: history-check.sh <history.jsonl> <parent commit>}
parent=${2:?usage: history-check.sh <history.jsonl> <parent commit>}
[ -f "$file" ] || die "$file does not exist"
case "$parent" in
  '' | *[!0-9a-f]*) die "the parent commit '$parent' is not a commit" ;;
  *[!0]*) ;;
  *) echo "history-check: no parent commit (checked 0 lines)" >&2; exit 0 ;;
esac
if grep -q "\"rivus\": *\"$parent[^\"]*\"" "$file"; then
  echo "history-check: the parent $parent is in $file ($(wc -l < "$file" | tr -d ' ') lines)" >&2
else
  echo "::warning::history.jsonl has no line for the parent commit $parent: the site may be older than the last deployment (its cache), and the lines in between would be lost (or CI did not run the parent: a newer push cancelled its waiting run)"
fi
