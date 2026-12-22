#!/usr/bin/env bash
# Usage: scripts/ci/push-base.sh     (the step `since` of the job `changes` of ci.yml, on a push to main; in a checkout with the whole history)
# Environment: GITHUB_REPOSITORY, GH_TOKEN (read of Actions).
# Prints `base=<sha>` for $GITHUB_OUTPUT: the commit of the latest successful push run of ci.yml on main that is an ancestor of HEAD, against which the path filters
# of a push are read. The commit before the push is not enough: CI cancels the waiting run of a push when a newer one arrives, and what that push changed would
# be run by nothing. `base=` (empty: dorny/paths-filter then reads `before` of the event) when no such run is among the latest ones. It fails when the runs cannot
# be read: nothing is skipped on a guess.
source "$(dirname "$0")/lib.sh"

repo=${GITHUB_REPOSITORY:-}
[ -n "$repo" ] || die "GITHUB_REPOSITORY is empty"
head=$(git rev-parse HEAD)
shas=$(gh api "repos/$repo/actions/workflows/ci.yml/runs?branch=main&event=push&status=success&per_page=50" --jq '.workflow_runs[].head_sha') \
  || die "could not read the runs of ci.yml on main"
base=
while IFS= read -r sha; do
  case "$sha" in '' | *[!0-9a-f]*) continue ;; esac
  [ "$sha" != "$head" ] || continue
  if git merge-base --is-ancestor "$sha" "$head" 2>/dev/null; then base=$sha; break; fi
done <<<"$shas"
log "the paths of this push are read against: ${base:-the commit before the push (no successful run of main found)}"
echo "base=$base"
