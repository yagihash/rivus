#!/usr/bin/env bash
# combo_dirs <lang>: the directions of the combos of rivus-bench that CI measures for the language, one per line (the artifact of each is bench-combos-<lang>-<dir>;
# see the job bench-combos of ci.yml). Sourced by pages-artifacts.sh and pages-merge.sh. A language that gets async fixtures (combos/<lang>/async/) is added to the case here and to
# the `include` of the job bench-combos in the same commit: the other languages have no job for it and no artifact.
combo_dirs() {
  echo arg
  echo ret
  echo xmod
  case "$1" in
    dart | go | rust) echo async ;;
  esac
}
