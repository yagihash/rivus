#!/usr/bin/env bash
# The ratchet of the std functions. Usage: scripts/ci/bench-std.sh [output directory (default: bench-out/std)] [benchcmp (default: built here)]
# bench-std-measure.sh (the step of the std functions in the job bench of ci.yml) calls it after `benchcmp std` wrote <dir>/std.json. The counts per language, kind and carry are checked against
# scripts/bench/baselines/std (`benchcmp std-ratchet -langs $BENCH_LANGS`): a worse silent_miss, false_positive or match fails, a better one fails until the
# baseline is updated, a match_caveat that differs fails. A pass must name every language of BENCH_LANGS (a language with no ground truth says so).
# When the check fails, the measured counts are printed as the baseline would hold them. In a pull request ($BASE_SHA is set) the baseline must not be worse than the
# one of the base (`benchcmp std-ratchet -base`; skipped while the base has no such file; a warning in the cases of scripts/ci/bench-base-mode.sh). The output goes to
# the end of <dir>/summary.md and the log. BENCH_STD_BASELINE names the baseline (for the test).
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/std}
benchcmp=${2:-}
export BENCH_LANGS=${BENCH_LANGS:-go,dart,rust}
baseline=${BENCH_STD_BASELINE:-scripts/bench/baselines/std}
[ -s "$out/std.json" ] || die "$out/std.json is missing or empty (bench-std-measure.sh writes it)"
work=$(mktemp -d "$TMP_DIR/bench-std.XXXXXX")
trap 'rm -rf "$work"' EXIT
if [ -z "$benchcmp" ]; then
  benchcmp=$work/benchcmp
  go build -o "$benchcmp" ./scripts/benchcmp
fi
status=0
res=$("$benchcmp" std-ratchet -counts "$out/std.json" -baseline "$baseline" -langs "$BENCH_LANGS" 2>&1) || status=$?
if [ "$status" -eq 0 ]; then
  IFS=, read -ra langs <<<"$BENCH_LANGS"
  for l in "${langs[@]}"; do
    case "$res" in *"$l: "[1-9]*" kinds"* | *"$l: no ground truth"*) ;; *) status=1; res="$res
benchcmp std-ratchet: FAIL (it did not report any kind of $l)" ;; esac
  done
fi
if [ "$status" -ne 0 ] && "$benchcmp" std-ratchet -counts "$out/std.json" -baseline "$work/measured.json" -update >/dev/null 2>&1; then
  res="$res
the measured counts, as benchcmp std-ratchet -update writes them for the languages measured here:
$(cat "$work/measured.json")"
fi
printf '\n## Ratchet (baselines/std)\n\n```\n%s\n```\n' "$res" >>"$out/summary.md"
printf '%s\n' "$res" >&2
bench_ratchet_base "benchcmp std-ratchet -base" "$baseline" "" "$benchcmp" "$work" skip std-ratchet
printf '\n## Ratchet (baselines/std, compared with base)\n\n```\n%s\n```\n' "$base_out" >>"$out/summary.md"
printf '%s\n' "$base_out" >&2
[ "$status" -eq 0 ] || bench_note_failure "ratchet of baselines/std" "$res"
[ "$base_status" -eq 0 ] || bench_note_failure "baselines/std against the base" "$base_out"
[ "$status" -eq 0 ] || die "the ratchet of the std functions failed (see $out/summary.md)"
[ "$base_status" -eq 0 ] || die "the check of baselines/std against the base failed (see $out/summary.md)"
