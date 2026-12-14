#!/usr/bin/env bash
# combo_dirs <lang>: the directions of the combos of rivus-bench that CI measures for the language, one per line (the artifact of each is bench-combos-<lang>-<dir>;
# see the job bench-combos of ci.yml). Sourced by pages-artifacts.sh and pages-merge.sh. A language that gets async, dyn or nest fixtures (combos/<lang>/async/, combos/<lang>/dyn/, combos/<lang>/nest/) is added to the case here, to combo_groups below (one line of it holds the direction) and to
# the upload steps of the job bench-combos (one per direction) in the same commit: the other languages have no job for it and no artifact.
# combo_dirs_all: every direction there is (what -dir of `benchcmp combos` takes, one per line), the same list as comboDirs of scripts/benchcmp/combos_lang.go
# (combos_dirs_test.go fails when they differ). A direction is added here, there, to combo_groups, to the upload steps of the job bench-combos, to default_groups below, and to the upload steps of the job bench-flow-default (one per direction) in the same commit
# (pages-artifacts_test.sh checks both matrices of ci.yml against this list).
combo_dirs_all() { printf '%s\n' arg ret xmod async dyn nest; }
# combo_dir_ok <value>: the value is both or exactly one line of combo_dirs_all (a whole-line match, so "arg ret" is not one).
combo_dir_ok() {
  local d
  [[ $1 == both ]] && return 0
  for d in $(combo_dirs_all); do [[ $1 == "$d" ]] && return 0; done
  return 1
}

combo_dirs() {
  echo arg
  echo ret
  echo xmod
  case "$1" in
    dart | go | rust) echo async; echo dyn; echo nest ;;
  esac
}

# combo_groups <lang>: how CI bundles the directions of the language into jobs of bench-combos, one job per line, the directions of a job separated by spaces. A job
# measures each of its directions on its own (scripts/ci/bench-combos-measure.sh, BENCH_COMBOS_DIRS) and keeps the artifact bench-combos-<lang>-<dir> of each, so the ratchets,
# the baselines and the artifacts are those of one job per direction; only the checkout and the setup are shared. The small directions are bundled so that the jobs do not
# wait for a runner one by one, and no job is longer than the longest direction alone (CI of 2026-12-14: Rust async 4 to 6 min; Go arg, ret and nest 45 to 100 s, Dart nest 76 s).
# Every direction of combo_dirs is in exactly one line (pages-artifacts_test.sh checks it).
combo_groups() {
  case "$1" in
    go) echo "arg ret nest dyn"; echo "xmod async" ;;
    dart) echo "arg ret nest"; echo "xmod async"; echo "dyn" ;;
    rust) echo "nest xmod"; echo "arg"; echo "ret"; echo "async"; echo "dyn" ;;
    *) combo_dirs "$1" ;;
  esac
}

# default_groups <lang>: how CI bundles the directions that the job bench-flow-default measures (the ones of the job bench-small, rows, ret and nest, are not here) into jobs, one job per line,
# the directions of a job separated by spaces. A job measures each of them as a run of its own (scripts/ci/bench-flow-default.sh, BENCH_DEFAULT_PARTS) and keeps the artifact
# bench-flow-default-<lang>-<dir> of each, so the ratchets, the baselines and the artifacts are those of one job per direction. Go and Dart cells are 80 to 140 s each, so they are
# bundled in pairs; Rust cells are 3 to 6 minutes and stay one per job. Every direction of combo_dirs but ret and nest is in exactly one line (pages-artifacts_test.sh checks it).
default_groups() {
  case "$1" in
    go | dart) echo "arg xmod"; echo "async dyn" ;;
    # the directions are read into a variable first: a `| grep -q` that closes the pipe at its first match makes the echo of combo_dirs fail with a broken pipe (pipefail)
    *) local have; have=" $(combo_dirs "$1" | tr '\n' ' ')"; for d in arg xmod async dyn; do [[ $have == *" $d "* ]] && echo "$d"; done ;;
  esac
}
