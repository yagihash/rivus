#!/usr/bin/env bash
# The ratchet of the codegen set. Usage: scripts/ci/bench-codegen.sh [output directory (default: bench-out/codegen)] [benchcmp (default: built here)]
# bench-codegen-measure.sh (the job bench of ci.yml, in the step of bench-small.sh) calls it after `benchcmp codegen` wrote <dir>/codegen.json (with -numeric-taint). The counts per language and fixture
# (<shape>--<mechanism>) are checked against scripts/bench/baselines/codegen (`benchcmp codegen-ratchet -langs $BENCH_LANGS`): the flow rows of a fixture as the rows of baselines/flow (a
# worse silent_miss, false_positive or match fails, a better one fails until the baseline is updated, a match_caveat that differs fails), control_ok as the programs' do, and the calls rows as the calls of baselines/calls are.
# A pass must name every language of BENCH_LANGS. When a check fails, the measured counts are printed as the baseline would hold them (the numbers to commit come from the log of CI).
# In a pull request ($BASE_SHA is set) the baseline must not be worse than the one of the base (`benchcmp codegen-ratchet -base`; skipped while the base has no such file; a
# warning, not a failure, in the cases of scripts/ci/bench-base-mode.sh). The output goes to the end of <dir>/summary.md and the log.
# BENCH_CODEGEN_BASELINE names the baseline (for the test).
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/codegen}
benchcmp=${2:-}
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
baseline=${BENCH_CODEGEN_BASELINE:-scripts/bench/baselines/codegen}
[ -s "$out/codegen.json" ] || die "$out/codegen.json is missing or empty (bench-codegen-measure.sh writes it)"
work=$(mktemp -d "$TMP_DIR/bench-codegen.XXXXXX")
trap 'rm -rf "$work"' EXIT
if [ -z "$benchcmp" ]; then
  # built first and then run, not `go run`: the messages of the go command must not mix into summary.md
  benchcmp=$work/benchcmp
  go build -o "$benchcmp" ./scripts/benchcmp
fi
status=0
res=$("$benchcmp" codegen-ratchet -counts "$out/codegen.json" -baseline "$baseline" -langs "$BENCH_LANGS" 2>&1) || status=$?
if [ "$status" -eq 0 ]; then
  IFS=, read -ra langs <<<"$BENCH_LANGS"
  for l in "${langs[@]}"; do
    case "$res" in *"$l: "[1-9]*" fixtures"* | *"$l: no ground truth"*) ;; *) status=1; res="$res
benchcmp codegen-ratchet: FAIL (it did not report any fixture of $l)" ;; esac
  done
fi
if [ "$status" -ne 0 ] && "$benchcmp" codegen-ratchet -counts "$out/codegen.json" -baseline "$work/measured.json" -update >/dev/null 2>&1; then
  res="$res
the measured counts, as benchcmp codegen-ratchet -update writes them for the languages measured here:
$(cat "$work/measured.json")"
  rm -f "$work/measured.json"
fi
printf '\n## Ratchet (baselines/codegen)\n\n```\n%s\n```\n' "$res" >>"$out/summary.md"
printf '%s\n' "$res" >&2
bench_ratchet_base "benchcmp codegen-ratchet -base" "$baseline" "" "$benchcmp" "$work" skip codegen-ratchet
printf '\n## Ratchet (baselines/codegen, compared with base)\n\n```\n%s\n```\n' "$base_out" >>"$out/summary.md"
printf '%s\n' "$base_out" >&2
[ "$status" -eq 0 ] || bench_note_failure "ratchet of baselines/codegen" "$res"
[ "$base_status" -eq 0 ] || bench_note_failure "baselines/codegen against the base" "$base_out"
[ "$status" -eq 0 ] || die "the ratchet of the codegen set failed (see $out/summary.md)"
[ "$base_status" -eq 0 ] || die "the check of baselines/codegen against the base failed (see $out/summary.md)"
