#!/usr/bin/env bash
# Usage: scripts/ci/pages-order.sh <head sha> <last published sha>
# pages.yml asks it whether the run of <head sha> may be published after the site whose last history.jsonl line is <last published sha>. It prints "publish" or "skip" on stdout
# (the reason on stderr) and exits 0; `gh api` is `repos/$GITHUB_REPOSITORY/compare/<head>...<last>`:
#   ahead     <last> is ahead of <head>: a newer run was published first                      -> skip
#   unknown   the compare API failed (the order could not be checked)                          -> skip, with a warning: only a commit whose order is known is published (the user's guard, #995)
#   other     behind, identical, diverged                                                      -> publish
# A skipped run publishes nothing and the site stays as it is; the next run publishes.
set -uo pipefail
head=${1:?usage: pages-order.sh <head sha> <last published sha>}
last=${2:?usage: pages-order.sh <head sha> <last published sha>}
status=$(gh api "repos/${GITHUB_REPOSITORY}/compare/${head}...${last}" --jq .status 2>/dev/null) || status=""
[ -n "$status" ] || status=unknown
case "$status" in
  ahead)
    echo "$head is older than the last published commit $last: nothing is published (a newer run was published first)" >&2
    echo skip ;;
  unknown)
    echo "::warning::the compare API failed for $head...$last: the order could not be checked, so nothing is published (run the workflow again)" >&2
    echo skip ;;
  *) echo publish ;;
esac
