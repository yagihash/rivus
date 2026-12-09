#!/usr/bin/env bash
# Checks that the languages of the baselines (scripts/bench/baseline.json, baseline-default.json, calls-baseline.json) are the languages of the matrix of the
# jobs bench-flow and bench-flow-default in .github/workflows/ci.yml, and that the languages of combos-baseline.json are the matrix of the job bench-combos. A language that is in a baseline but not in the matrix is never measured by the CI of a
# pull request, so its ratchet is not seen there (and a language in the matrix with no baseline fails the job). Usage: scripts/ci/bench-langs_test.sh
source "$(dirname "$0")/lib.sh"
wf=.github/workflows/ci.yml

# baseline_langs <file>: the top-level keys of a baseline (two-space indent, as the writers of the files make them), sorted, on one line.
# "<lang>:ret" (combos-baseline.json: the return direction of a language, rivus-bench v0.11.0) is the language, measured by the same job.
baseline_langs() { grep -E '^  "[a-z]+(:ret|:xmod|:async)?": \{' "$1" | sed -E 's/^  "([a-z]+)(:ret|:xmod|:async)?".*/\1/' | sort -u | tr '\n' ' '; }

# matrix_langs <job>: the `lang: [a, b]` of a job of the workflow, sorted, on one line.
matrix_langs() {
  awk -v job="$1" '
    /^  [A-Za-z0-9_-]+:/ { cur = $1; sub(/:$/, "", cur) }
    cur == job && /^ +lang: *\[/ { s = $0; sub(/^ +lang: *\[/, "", s); sub(/\].*$/, "", s); gsub(/ /, "", s); print s; exit }
  ' "$wf" | tr ',' '\n' | sort | tr '\n' ' '
}

n=0
check() { # <job> <baseline files...>
  local job=$1 want got f
  shift
  want=$(matrix_langs "$job")
  [ -n "${want// /}" ] || die "$job: no matrix lang found in $wf"
  for f in "$@"; do
    got=$(baseline_langs "$f")
    [ -n "${got// /}" ] || die "$f: no language found"
    [ "$got" = "$want" ] || die "$f has the languages [$got] but the matrix of $job has [$want]: the CI of a pull request does not see the ratchet of a language that is not in both"
    n=$((n + 1))
  done
}
check bench-flow scripts/bench/baseline.json scripts/bench/calls-baseline.json
check bench-flow-default scripts/bench/baseline-default.json
check bench-combos scripts/bench/combos-baseline.json
check bench-programs scripts/bench/programs-baseline.json
need_nonzero "baselines compared with a matrix" "$n"
