#!/usr/bin/env bash
# Checks that the languages of the baselines (the files of scripts/bench/baselines/flow, flow-default and calls) are the languages of the matrix of the
# jobs bench-flow and bench-flow-default in .github/workflows/ci.yml, that the languages of baselines/combos are the matrix of the job bench-combos, and so are those of baselines/programs and baselines/axes (bench-programs, bench-axes). A language that is in a baseline but not in the matrix is never measured by the CI of a
# pull request, so its ratchet is not seen there (and a language in the matrix with no baseline fails the job). Usage: scripts/ci/bench-langs_test.sh
source "$(dirname "$0")/lib.sh"
wf=.github/workflows/ci.yml

# baseline_langs <dir>: the languages of a baseline, which is a directory with a file <lang>[-<dir>].json per language (and direction), sorted, on one line.
# "<lang>-ret" (baselines/combos: the return direction of a language) is the language, measured by the same job.
baseline_langs() { ls "$1" | sed -E 's/^([a-z]+)(-[a-z]+)?\.json$/\1/' | sort -u | tr '\n' ' '; }

# matrix_langs <job>: the languages of the matrix of a job of the workflow, sorted, on one line. The matrix is made from the output bench_langs of the job `changes` (a push to main:
# every language, scripts/ci/bench-langs.sh --all); a job whose `lang:` is not that has a matrix of its own, and fails here.
matrix_langs() {
  awk -v job="$1" '
    /^  [A-Za-z0-9_-]+:/ { cur = $1; sub(/:$/, "", cur) }
    cur == job && /^ +lang: .*fromJSON\(needs\.changes\.outputs\.bench_langs\)/ { f = 1 }
    cur == job && /include: .*fromJSON\(needs\.changes\.outputs\.bench_combos\)/ { f = 1 }
    END { exit !f }
  ' "$wf" || return 0
  scripts/ci/bench-langs.sh --all | sed -n 's/^bench_langs=//p' | tr -d '[]"' | tr ',' '\n' | sort | tr '\n' ' '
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
check bench-flow scripts/bench/baselines/flow scripts/bench/baselines/calls
check bench-flow-default scripts/bench/baselines/flow-default
check bench-combos scripts/bench/baselines/combos
check bench-programs scripts/bench/baselines/programs
check bench-axes scripts/bench/baselines/axes
need_nonzero "baselines compared with a matrix" "$n"
