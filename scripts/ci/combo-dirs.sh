#!/usr/bin/env bash
# combo_dirs <lang>: the directions of the combos of rivus-bench that CI measures for the language, one per line (the artifact of each is bench-combos-<lang>-<dir>;
# see the job bench-combos of ci.yml). Sourced by pages-artifacts.sh and pages-merge.sh. A language that gets async or dyn fixtures (combos/<lang>/async/, combos/<lang>/dyn/) is added to the case here and to
# the `include` of the job bench-combos in the same commit: the other languages have no job for it and no artifact.
# combo_dirs_all: every direction there is (what -dir of `benchcmp combos` takes, one per line), the same list as comboDirs of scripts/benchcmp/combos_lang.go
# (combos_dirs_test.go fails when they differ). A direction is added here, there, to the matrix of the job bench-combos and to the `part` of the matrix of the job bench-flow-default in the same commit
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
    dart | go | rust) echo async; echo dyn ;;
  esac
  case "$1" in
    go) echo nest ;;
  esac
}
