#!/usr/bin/env bash
# Usage: git diff --name-only HEAD^ HEAD | scripts/ci/pages-paths.sh
# Exits 0 when a changed path (one per line on stdin) is one that changes the measurement, 1 when none is. pages.yml publishes a push to main only when it is: a push of README.md,
# CHANGELOG.md, renovate.json, LICENSE, the other workflows or the README.md of an extractor is not measured (no line in history.jsonl for it). CI itself runs for every push to main
# (the filter `code` of `changes` in ci.yml is true on a push), so this list is the one place that says which pushes are published (it was `on.push.paths` of pages.yml before
# pages.yml ran on workflow_run). Keep it in step with the filter `code` of the job `changes` in ci.yml (a new top-level directory goes into both), but for skills/: `code` has it because the tests
# read its documents, and it is not here because a document does not change the measurement.
# It reads all of stdin before it answers (it never exits at the first line that matches): `git diff` writes a list longer than a pipe (about 64KB) in several writes, and a reader that
# leaves early makes it die of SIGPIPE, which `pipefail` in the caller turns into "nothing is published".
set -euo pipefail
n=0 hit=0
while IFS= read -r p || [ -n "$p" ]; do
  [ -n "$p" ] || continue
  n=$((n + 1))
  # the README.md right under extractor/<name>/ only (a `*` of `case` would match a `/` too, and leave out the README.md of a deeper directory: the filter `code` of ci.yml does not)
  if [[ $p =~ ^extractor/[^/]+/README\.md$ ]]; then continue; fi
  case "$p" in
    go.mod | go.sum | Makefile | .github/workflows/pages.yml | cmd/* | internal/* | testdata/* | extractor/* | scripts/* | make/*) hit=1 ;;
  esac
done
[ "$n" -gt 0 ] || echo "pages-paths: no changed path on stdin" >&2
[ "$hit" -eq 1 ]
