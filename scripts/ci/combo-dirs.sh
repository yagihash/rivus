#!/usr/bin/env bash
# combo_dirs <lang>: the directions of the combos of rivus-bench that CI measures for the language, one per line (the artifact of each is bench-combos-<lang>-<dir>;
# see the job bench of ci.yml). Sourced by pages-artifacts.sh and pages-merge.sh. A language that gets async, dyn, nest or try fixtures (combos/<lang>/async/, combos/<lang>/dyn/, combos/<lang>/nest/, combos/<lang>/try/) is added to the case here, to bench_groups below (one line of it holds the direction) and to
# the upload steps of the job bench (one per direction) in the same commit: the other languages have no job for it and no artifact.
# combo_dirs_all: every direction there is (what -dir of `benchcmp combos` takes, one per line), the same list as comboDirs of scripts/benchcmp/combos_lang.go
# (combos_dirs_test.go fails when they differ). A direction is added here, there, to bench_groups, to the upload steps of the job bench, to default_groups below, and to the upload steps of the job bench-flow-default (one per direction) in the same commit
# (pages-artifacts_test.sh checks both matrices of ci.yml against this list).
combo_dirs_all() { printf '%s\n' arg ret xmod async dyn nest try; }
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
    dart | go | rust) echo async; echo dyn; echo nest; echo try ;;
  esac
}

# bench_groups <lang>: how CI bundles the measurements of the language into jobs of the job `bench`, one job per line, the measurements of a job separated by spaces. This is the one
# place where the groups are defined (bench-langs.sh makes the matrix of the job from it). A measurement is `flow` (bench-flow.sh, artifact bench-flow-<lang>), `small` (bench-small.sh: the
# default-flag rows, ret and nest, the programs and the axes), `std` (bench-std-measure.sh for the language, artifact bench-std-<lang>) or a direction of the combos (bench-combos-measure.sh,
# artifact bench-combos-<lang>-<dir>). A job runs each of its measurements as a step of its own that checks its own ratchet, and a failed one does not stop the ones after it, so the
# ratchets, the baselines and the artifacts are those of one job per measurement; only the checkout and the setup are shared. The lines are packed so that a job is about
# 270 s at most with its setup (the seconds of each measurement are in the pull request that set the groups; Rust's dyn and async are one direction each and cannot be split further). Every direction of combo_dirs is in exactly one line (pages-artifacts_test.sh checks it),
# and every measurement of a language, flow, small and std with them, is in exactly one line (bench-job_test.sh checks it).
bench_groups() {
  case "$1" in
    go) echo "flow small std"; echo "arg ret nest"; echo "dyn async"; echo "xmod try" ;;
    dart) echo "flow small std arg"; echo "dyn ret nest"; echo "xmod async try" ;;
    rust) echo "dyn"; echo "flow std"; echo "small"; echo "arg nest"; echo "ret try"; echo "xmod"; echo "async" ;;
    *) echo "flow small std $(combo_dirs "$1" | tr '\n' ' ')" ;;
  esac
}

# default_groups <lang>: how CI bundles the directions that the job bench-flow-default measures (the ones of the job bench-small, rows, ret and nest, are not here) into jobs, one job per line,
# the directions of a job separated by spaces. A job measures each of them as a run of its own (scripts/ci/bench-flow-default.sh, BENCH_DEFAULT_PARTS) and keeps the artifact
# bench-flow-default-<lang>-<dir> of each, so the ratchets, the baselines and the artifacts are those of one job per direction. The cells are bundled so that a job, setup included, stays under about 270 s: Go's xmod is the long one (about 3 minutes) and has a job to itself,
# Dart's are in pairs, Rust's arg and xmod are one per job and its async and dyn (about 90 s each) are a pair. Every direction of combo_dirs but ret and nest is in exactly one line (pages-artifacts_test.sh checks it).
default_groups() {
  case "$1" in
    go) echo "arg async dyn"; echo "xmod" ;;
    dart) echo "arg xmod"; echo "async dyn" ;;
    rust) echo "arg"; echo "xmod"; echo "async dyn" ;;
    # the directions are read into a variable first: a `| grep -q` that closes the pipe at its first match makes the echo of combo_dirs fail with a broken pipe (pipefail)
    *) local have; have=" $(combo_dirs "$1" | tr '\n' ' ')"; for d in arg xmod async dyn; do [[ $have == *" $d "* ]] && echo "$d"; done ;;
  esac
}
