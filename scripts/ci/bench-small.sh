#!/usr/bin/env bash
# A step of the job bench. Usage: BENCH_LANGS=<lang> scripts/ci/bench-small.sh [output directory (default: small-out)]
# The cells of about a minute, one language per job, one after the other, each as the job of its own did before: the rows, `ret`, `nest` and `try` of the flow of values with the default
# flags (bench-flow-default.sh with BENCH_DEFAULT_PART into <dir>/default-<part>), the programs (bench-programs-measure.sh into <dir>/programs) and the axes (bench-axes-measure.sh into
# <dir>/axes) and the codegen set (bench-codegen-measure.sh into <dir>/codegen). ci.yml keeps each directory as the artifact it kept before. Each item checks its own ratchet (the script of the item does); one that fails does not stop the ones after it,
# and the script fails at the end when any failed. An item that exits 0 and wrote no file fails too: ci.yml's upload of the item has `if-no-files-found: error` as the job of its own had,
# and this check holds it for the rest. BENCH_SMALL_DEFAULT, BENCH_SMALL_PROGRAMS and BENCH_SMALL_AXES and BENCH_SMALL_CODEGEN name the four measuring scripts (for the test).
source "$(dirname "$0")/lib.sh"
out=${1:-small-out}
[ -n "${BENCH_LANGS:-}" ] || die "BENCH_LANGS is not set"
case "$BENCH_LANGS" in *,*) die "BENCH_LANGS must be one language: $BENCH_LANGS" ;; esac
default_cmd=${BENCH_SMALL_DEFAULT:-scripts/ci/bench-flow-default.sh}
programs_cmd=${BENCH_SMALL_PROGRAMS:-scripts/ci/bench-programs-measure.sh}
axes_cmd=${BENCH_SMALL_AXES:-scripts/ci/bench-axes-measure.sh}
codegen_cmd=${BENCH_SMALL_CODEGEN:-scripts/ci/bench-codegen-measure.sh}
deps_cmd=${BENCH_SMALL_DEPS_CMD:-scripts/ci/bench-deps.sh}
rm -rf "$out"
mkdir -p "$out"
failed=()
# run_item <name> <directory> <command> [environment assignment]
run_item() {
  local name=$1 dir=$out/$2 status=0
  shift 2
  echo "::group::$BENCH_LANGS $name" >&2
  # the third and fourth arguments of the call: the command, and the part for bench-flow-default (empty for the others)
  if [ -n "${2:-}" ]; then BENCH_DEFAULT_PART=$2 bench_run "$name" "$1" "$dir" || status=$?; else bench_run "$name" "$1" "$dir" || status=$?; fi
  echo "::endgroup::" >&2
  if [ "$status" -eq 0 ] && [ -z "$(find "$dir" -type f -size +0 -print -quit 2>/dev/null)" ]; then
    log "$name: exit 0 but no output in $dir"
    bench_note "$name" "exit 0 but no output in $dir"
    status=1
  fi
  if [ "$status" -ne 0 ]; then
    log "$name failed (exit $status)"
    failed+=("$name")
  fi
}
# BENCH_SMALL_FLOW_DEFAULT=false leaves the four items of the default flags out (a pull request that changes nothing of that measurement: ci.yml, bench-langs.sh)
if [ "${BENCH_SMALL_FLOW_DEFAULT:-true}" = true ]; then
  run_item default:rows default-rows "$default_cmd" rows
  run_item default:ret default-ret "$default_cmd" ret
  run_item default:nest default-nest "$default_cmd" nest
  run_item default:try default-try "$default_cmd" try
fi
# The work limits on small programs with well-known dependencies (bench-deps.sh; Go only, about two minutes): BENCH_SMALL_DEPS=true|false|auto (default auto: a pull request runs it when it changes the
# models, the packs, this watch or its programs; main (no $BASE_SHA) always, and a change list that cannot be read too).
deps_wanted() {
  [ "$BENCH_LANGS" = go ] || return 1
  case "${BENCH_SMALL_DEPS:-auto}" in true) return 0 ;; false) return 1 ;; esac
  [ -n "${BASE_SHA:-}" ] || return 0
  local files p
  files=$(bench_changed_files "$(bench_base_sha)")
  [ -n "$files" ] || return 0
  while IFS= read -r p; do
    case "$p" in
      internal/model/builtin/*_test.go) ;;
      internal/model/builtin/* | internal/packs/* | testdata/go-deps/* | scripts/ci/bench-deps.sh | scripts/bench/deps.json | scripts/ci/bench-small.sh | scripts/ci/lib.sh) return 0 ;;
    esac
  done <<<"$files"
  return 1
}
run_item programs programs "$programs_cmd"
run_item axes axes "$axes_cmd"
run_item codegen codegen "$codegen_cmd"
if deps_wanted; then run_item deps deps "$deps_cmd"; fi
[ "${#failed[@]}" -eq 0 ] || die "failed: ${failed[*]}"
