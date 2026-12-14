#!/usr/bin/env bash
# The job bench-groups. Usage: BENCH_LANGS=<lang> scripts/ci/bench-group.sh <group> [output directory (default: group-out)]
# It runs the items of the group (scripts/ci/bench-groups.sh) one after the other, each as the job of its own did before: bench-combos-measure.sh with BENCH_COMBOS_DIR,
# or bench-flow-default.sh with BENCH_DEFAULT_PART, into <output directory>/combos-<dir> or <output directory>/default-<part> (ci.yml keeps each as the artifact it kept before).
# An item that fails does not stop the ones after it (a failed ratchet must not hide the others): the script fails at the end when any failed. An item of a direction that the
# language has no job for (combo_dirs of combo-dirs.sh) is not run. BENCH_GROUP_COMBOS and BENCH_GROUP_DEFAULT name the two measuring scripts (for the test).
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/bench-groups.sh"
group=${1:-}
out=${2:-group-out}
[ -n "${BENCH_LANGS:-}" ] || die "BENCH_LANGS is not set"
case "$BENCH_LANGS" in *,*) die "BENCH_LANGS must be one language: $BENCH_LANGS" ;; esac
items=$(bench_group_items "$group") || die "unknown group '$group' (one of: $(bench_groups | tr '\n' ' '))"
dirs=" $(combo_dirs "$BENCH_LANGS" | tr '\n' ' ') "
combos_cmd=${BENCH_GROUP_COMBOS:-scripts/ci/bench-combos-measure.sh}
default_cmd=${BENCH_GROUP_DEFAULT:-scripts/ci/bench-flow-default.sh}
mkdir -p "$out"
failed=()
while IFS= read -r item; do
  kind=${item%%:*} part=${item#*:}
  # rows is not a direction; every other part is, and is run only for a language that has it
  if [ "$part" != rows ] && [[ $dirs != *" $part "* ]]; then
    log "$item: $BENCH_LANGS has no job for this direction, skipped"
    continue
  fi
  echo "::group::$BENCH_LANGS $item" >&2
  status=0
  case "$kind" in
    combos) BENCH_COMBOS_DIR=$part "$combos_cmd" "$out/combos-$part" || status=$? ;;
    default) BENCH_DEFAULT_PART=$part "$default_cmd" "$out/default-$part" || status=$? ;;
    *) die "unknown item '$item'" ;;
  esac
  echo "::endgroup::" >&2
  if [ "$status" -ne 0 ]; then
    log "$item failed (exit $status)"
    failed+=("$item")
  fi
done <<<"$items"
[ "${#failed[@]}" -eq 0 ] || die "failed: ${failed[*]}"
