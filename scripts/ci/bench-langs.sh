#!/usr/bin/env bash
# Usage: git diff --name-only HEAD^1 HEAD | scripts/ci/bench-langs.sh        (a pull request: the languages whose bench has to run)
#        scripts/ci/bench-langs.sh --all                                       (a push to main, a run by hand: every language)
# Writes `bench_langs=["go","dart"]` and `bench_combos=[{"lang":"go","dir":"arg"},...]` (the matrix of the job bench-combos: combo_dirs of combo-dirs.sh for each language)
# in the format of $GITHUB_OUTPUT. The jobs bench-flow, bench-flow-default, bench-programs, bench-axes and bench-combos build their matrix from these.
# A path that is not tied to one language (the tool, the scripts, the workflow, a testdata directory that no language owns) runs every language: what is not known is run.
# A path of one language (its extractor, its testdata, its baselines under scripts/bench/baselines/<kind>/<lang>*.json) runs that language only.
# An empty list (nothing could be read) runs every language too.
set -euo pipefail
source "$(dirname "$0")/combo-dirs.sh"
langs_all="go dart rust"
go=0 dart=0 rust=0 n=0

if [ "${1:-}" = --all ]; then
  go=1 dart=1 rust=1 n=1
else
  while IFS= read -r p || [ -n "$p" ]; do
    [ -n "$p" ] || continue
    n=$((n + 1))
    case "$p" in
      extractor/*/README.md) ;; # the README right under an extractor runs no bench (the filters of `changes` leave it out too)
      extractor/dart/*) dart=1 ;;
      extractor/rust/*) rust=1 ;;
      testdata/dart | testdata/dart/* | testdata/dart-* | testdata/zoo-dart | testdata/zoo-dart/* | testdata/zoo-dart-*) dart=1 ;;
      testdata/rust | testdata/rust/* | testdata/rust-* | testdata/zoo-rust | testdata/zoo-rust/* | testdata/zoo-rust-*) rust=1 ;;
      testdata/go | testdata/go/* | testdata/go-* | testdata/zoo-go | testdata/zoo-go/* | testdata/zoo-go-*) go=1 ;;
      scripts/bench/baselines/*/dart*.json) dart=1 ;;
      scripts/bench/baselines/*/rust*.json) rust=1 ;;
      scripts/bench/baselines/*/go*.json) go=1 ;;
      extractor/*) ;; # another extractor directory: no bench
      go.mod | go.sum | Makefile | cmd/* | internal/* | scripts/* | make/* | testdata/* | .github/workflows/ci.yml | .github/workflows/pages.yml) go=1 dart=1 rust=1 ;;
      # what no bench reads (the other workflows and settings, the documents, the skills)
      .github/* | README.md | */README.md | CHANGELOG.md | LICENSE | renovate.json | skills/* | docs/*) ;;
      # a path that is not known (a new top-level directory ...) runs every language
      *) go=1 dart=1 rust=1 ;;
    esac
  done
  # a list that was empty (a failed `git diff`) is not "nothing changed"
  if [ "$n" -eq 0 ]; then go=1 dart=1 rust=1; fi
fi

langs=() sep="" json="["
for l in $langs_all; do
  eval "on=\$$l"
  [ "$on" = 1 ] || continue
  langs+=("$l")
  json+="$sep\"$l\""
  sep=","
done
json+="]"
combos="[" sep=""
for l in "${langs[@]}"; do
  for d in $(combo_dirs "$l"); do
    combos+="$sep{\"lang\":\"$l\",\"dir\":\"$d\"}"
    sep=","
  done
done
combos+="]"
echo "bench_langs=$json"
echo "bench_combos=$combos"
