#!/usr/bin/env bash
# The ratchet of the programs. Usage: scripts/ci/bench-programs.sh [output directory (default: bench-out/programs)] [benchcmp (default: built here)]
# bench-programs-measure.sh (the job bench-small of ci.yml) calls it after `benchcmp programs` wrote <dir>/programs.json (with -numeric-taint and the calls) and
# <dir>/default/programs.json (the default flags: the flow rows of type string, no calls). The counts per language and program are checked against
# scripts/bench/baselines/programs (`benchcmp programs-ratchet -langs $BENCH_LANGS`): the flow rows of a program as the rows of baselines/flow (a worse
# silent_miss, false_positive or match fails, a better one fails until the baseline is updated, a match_caveat that differs fails), the calls rows as
# baselines/calls (with extra), and the flow rows of the default flags against the side flow_default. A pass must name every language of BENCH_LANGS.
# When a check fails, the measured counts are printed as the baseline would hold them (the numbers to commit come from the log of CI).
# In a pull request ($BASE_SHA is set) the baseline must not be worse than the one of the base (`benchcmp programs-ratchet -base`; skipped while the base has no
# such file; a warning, not a failure, in the cases of scripts/ci/bench-base-mode.sh). The output goes to the end of <dir>/summary.md and the log.
# BENCH_PROGRAMS_BASELINE names the baseline (for the test).
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/programs}
benchcmp=${2:-}
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
baseline=${BENCH_PROGRAMS_BASELINE:-scripts/bench/baselines/programs}
[ -s "$out/programs.json" ] || die "$out/programs.json is missing or empty (bench-programs-measure.sh writes it)"
[ -s "$out/default/programs.json" ] || die "$out/default/programs.json is missing or empty (bench-programs-measure.sh writes it)"
work=$(mktemp -d "$TMP_DIR/bench-programs.XXXXXX")
trap 'rm -rf "$work"' EXIT
if [ -z "$benchcmp" ]; then
  # built first and then run, not `go run`: the messages of the go command must not mix into summary.md
  benchcmp=$work/benchcmp
  go build -o "$benchcmp" ./scripts/benchcmp
fi
status=0
# check <title> <counts> [benchcmp programs-ratchet flags...]: one side of the baseline; a pass names every language it compared
check() {
  local title=$1 counts=$2 st=0 res l
  shift 2
  res=$("$benchcmp" programs-ratchet "$@" -counts "$counts" -baseline "$baseline" -langs "$BENCH_LANGS" 2>&1) || st=$?
  if [ "$st" -eq 0 ]; then
    IFS=, read -ra langs <<<"$BENCH_LANGS"
    for l in "${langs[@]}"; do
      case "$res" in *"$l: "[1-9]*" programs"* | *"$l: no ground truth"*) ;; *) st=1; res="$res
benchcmp programs-ratchet: FAIL (it did not report any program of $l)" ;; esac
    done
  fi
  if [ "$st" -ne 0 ] && "$benchcmp" programs-ratchet "$@" -counts "$counts" -baseline "$work/measured.json" -update >/dev/null 2>&1; then
    res="$res
the measured counts, as benchcmp programs-ratchet -update writes them for the languages measured here:
$(cat "$work/measured.json")"
    rm -f "$work/measured.json"
  fi
  printf '\n## %s\n\n```\n%s\n```\n' "$title" "$res" >>"$out/summary.md"
  printf '%s\n' "$res" >&2
  [ "$st" -eq 0 ] || { status=1; bench_note_failure "$title" "$res"; }
}
check "Ratchet (baselines/programs)" "$out/programs.json"
check "Ratchet (baselines/programs, default flags)" "$out/default/programs.json" -default-flags
bench_ratchet_base "benchcmp programs-ratchet -base" "$baseline" "" "$benchcmp" "$work" skip programs-ratchet
printf '\n## Ratchet (baselines/programs, compared with base)\n\n```\n%s\n```\n' "$base_out" >>"$out/summary.md"
printf '%s\n' "$base_out" >&2
[ "$base_status" -eq 0 ] || bench_note_failure "baselines/programs against the base" "$base_out"
[ "$status" -eq 0 ] || die "the ratchet of the programs failed (see $out/summary.md)"
[ "$base_status" -eq 0 ] || die "the check of baselines/programs against the base failed (see $out/summary.md)"
