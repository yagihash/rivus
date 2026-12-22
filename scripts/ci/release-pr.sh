#!/usr/bin/env bash
# The check of the release pull request of tagpr (the job `release-pr` of .github/workflows/ci.yml). It replaces the heavy jobs there:
#   1. the files that changed against the base are CHANGELOG.md and nothing else (the release PR changes nothing else: .tagpr has versionFile "-");
#   2. the CI of the base commit (a push to main, workflow ci.yml) succeeded; if it is still running (or has not started), wait for it.
# Usage: scripts/ci/release-pr.sh <base sha> <head sha>      Environment: GITHUB_REPOSITORY, GH_TOKEN (read of Actions), and for the tests:
#   RELEASE_PR_REPO_DIR (the git directory; default: the repository), RELEASE_PR_WAIT (seconds to wait at most; default 2400), RELEASE_PR_POLL (seconds between asks; default 20).
# It prints the number of the files it looked at, the base commit and the conclusion of its CI; it fails when it could not look at anything.
source "$(dirname "$0")/lib.sh"

base=${1:-}; head=${2:-}
[ -n "$base" ] && [ -n "$head" ] || die "usage: release-pr.sh <base sha> <head sha>"
case "$base$head" in *[!0-9a-f]*) die "the commits '$base' '$head' are not hashes" ;; esac
repo=${GITHUB_REPOSITORY:-}
[ -n "$repo" ] || die "GITHUB_REPOSITORY is empty"
dir=${RELEASE_PR_REPO_DIR:-$ROOT}
wait_max=${RELEASE_PR_WAIT:-2400}
poll=${RELEASE_PR_POLL:-20}

# 1. the files
files=$(git -C "$dir" diff --name-only "$base...$head") || die "git diff $base...$head failed"
n=$(printf '%s\n' "$files" | grep -c . || true)
need_nonzero "files changed" "$n"
others=$(printf '%s\n' "$files" | grep -vx 'CHANGELOG.md' || true)
if [ -n "$others" ]; then
  printf '%s\n' "$others" >&2
  die "the release pull request changes files other than CHANGELOG.md (the other jobs run as in any pull request, and this check fails so that it is looked at)"
fi
echo "files: $n (CHANGELOG.md only)" >&2

# 2. the CI of the base commit
echo "base commit: $base" >&2
while :; do
  row=$(gh api "repos/$repo/actions/workflows/ci.yml/runs?head_sha=$base&event=push&per_page=20" \
    --jq '.workflow_runs | map(select(.head_branch == "main")) | sort_by(.created_at) | reverse | .[0] | if . == null then "none" else "\(.status) \(.conclusion // "-")" end') \
    || die "could not read the runs of ci.yml for $base"
  status=${row%% *}; conclusion=${row#* }
  if [ "$status" = completed ]; then
    echo "CI of the base commit: $conclusion" >&2
    # a run of main that waited is cancelled when a newer push arrives; tagpr then updates the release pull request to that commit, which starts this check again
    [ "$conclusion" != cancelled ] || log "a newer push to main cancels the waiting run of the commit before it: the release pull request has to be on the newer commit"
    [ "$conclusion" = success ] || die "the CI of the base commit $base ended with '$conclusion'"
    break
  fi
  [ "$SECONDS" -lt "$wait_max" ] || die "the CI of the base commit $base did not finish in ${wait_max}s (state: $status)"
  echo "CI of the base commit: $status; waiting ${poll}s" >&2
  sleep "$poll"
done
echo "release-pr: ok" >&2
