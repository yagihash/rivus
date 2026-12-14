#!/usr/bin/env bash
# The groups of the job bench-groups of ci.yml: the combos (scripts/ci/bench-combos-measure.sh, one direction) and the flow of values with the default flags
# (scripts/ci/bench-flow-default.sh, `rows` or one direction) that one job measures one after the other, so that a job pays the checkout, the toolchain and the
# extractor once and runs about 6 to 8 minutes, not 1 to 3. Sourced by bench-group.sh and by pages-artifacts_test.sh.
# An item is "combos:<dir>" or "default:<part>". The groups are balanced by the times of CI run 49159378799 (a push to main): the sum of the items of a group
# is 5 to 8 minutes for each of go, dart and rust. Every item of every language is in exactly one group (pages-artifacts_test.sh checks it against combo_dirs_all),
# and the artifact of an item keeps its name (bench-combos-<lang>-<dir>, bench-flow-default-<lang>-<part>), which pages-artifacts.sh lists for Pages.
source "$(dirname "${BASH_SOURCE[0]}")/combo-dirs.sh"
# bench_groups: the groups there are, one per line (the `group` of the matrix of bench-groups in ci.yml)
bench_groups() { printf '%s\n' g1 g2 g3 g4 g5; }
# bench_group_items <group>: the items of the group, one per line
bench_group_items() {
  case "$1" in
    g1) printf '%s\n' combos:xmod combos:nest default:ret default:nest ;;
    g2) printf '%s\n' default:xmod default:rows default:dyn ;;
    g3) printf '%s\n' combos:async default:async ;;
    g4) printf '%s\n' combos:arg default:arg ;;
    g5) printf '%s\n' combos:ret combos:dyn ;;
    *) return 1 ;;
  esac
}
