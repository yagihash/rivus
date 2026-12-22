#!/usr/bin/env bash
# Usage: scripts/ci/pages-base.sh <last published commit, may be empty>     (pages.yml, in a checkout with the whole history)
# Prints the commit since which pages.yml reads what changed (scripts/ci/pages-paths.sh): the last published one when it is an earlier commit of HEAD, else HEAD^.
# HEAD^ alone would miss the changes of a push whose CI run was cancelled by a newer push, and a newer push of documents only would then publish nothing of them.
# The argument is the `rivus` field of history.jsonl (a short or a full hash); anything else, or a commit this checkout does not have, gives HEAD^.
source "$(dirname "$0")/lib.sh"

last=${1-}
base=HEAD^
case "$last" in
  '' | *[!0-9a-f]*) ;;
  *)
    sha=$(git rev-parse --verify --quiet "$last^{commit}" || true)
    if [ -n "$sha" ] && [ "$sha" != "$(git rev-parse HEAD)" ] && git merge-base --is-ancestor "$sha" HEAD; then base=$sha; fi ;;
esac
echo "$base"
