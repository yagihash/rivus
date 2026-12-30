#!/usr/bin/env bash
# Checks what is said when the bench fails (scripts/ci/bench-step.sh and bench-reasons.sh), with real ratchets on counts written here: two checks that fail are both
# named at the end of the log and at the top of the summary, the next step follows from the counts, and the statuses are the checks' own. Usage: scripts/ci/bench-reasons_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-reasons-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
test_benchcmp "$t/benchcmp"
# the files of a job of its own, apart from those of the run that runs this test
export RUNNER_TEMP=$t GITHUB_STEP_SUMMARY=$t/summary BENCH_SUMMARY_LATER=1 BENCH_LANGS=go
unset BASE_SHA BENCH_REASONS GITHUB_RUN_ID
TMP_DIR=$t
stdjson() { # stdjson <match>: a std.json with one kind of go
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"kinds":{"strings":{"total":{"rows":3,"classes":{}},"carries":{"whole":{"rows":3,"classes":{"match":%s,"silent_miss":1}}}}},"total":{"total":{"rows":3,"classes":{}},"carries":{}}}}}\n' "$1"
}
mkdir -p "$t/a" "$t/b"
stdjson 2 >"$t/a/std.json"
"$t/benchcmp" std-ratchet -counts "$t/a/std.json" -baseline "$t/baseline.json" -update >/dev/null
step() { # step <dir> : the std ratchet of <dir> as a step of the job
  BENCH_STD_BASELINE="$t/baseline.json" scripts/ci/bench-step.sh scripts/ci/bench-std.sh "$1" "$t/benchcmp" >"$t/log" 2>&1
}
: >"$t/summary"
step "$t/a" || { cat "$t/log"; die "the same counts failed"; }
grep -q 'why the bench failed' "$t/log" && die "a pass said why it failed"
scripts/ci/bench-reasons.sh >"$t/log" 2>&1 || die "bench-reasons failed with nothing to say"
[ ! -s "$t/summary" ] || die "a job that passed has a summary of reasons: $(cat "$t/summary")"

# only better counts: the next step is the new baseline
stdjson 3 >"$t/a/std.json"
step "$t/a" && die "a better count passed"
[ "$(tail -n 1 "$t/log")" = "next: the counts only got better or changed: write the new baseline (scripts/bench/from-ci.sh <run-id>) and commit it." ] ||
  die "the last line for a better count: $(tail -n 3 "$t/log")"

# a better count beside a row of the baseline that was not measured, or that is gone from the baseline of the change: never the advice to write the baseline
# lost <line of benchcmp>: a check that noted a better count and that line
lost() {
  rm -f "$t/lost"
  BENCH_REASONS=$t/lost bench_note_failure check "  go/strings whole: match 2 -> 3 (better)
  $1"
  BENCH_REASONS=$t/lost bench_reasons >"$t/log"
  grep -qF "$1" "$t/log" || die "the reasons lack '$1': $(cat "$t/log")"
  case "$(tail -n 1 "$t/log")" in "next: a count got worse or is gone"*) ;; *) die "'$1' beside a better count does not say to stop: $(tail -n 1 "$t/log")" ;; esac
}
# the real ratchet: strings got better and bytes, which the baseline holds, was not measured
kind='{"total":{"rows":3,"classes":{}},"carries":{"whole":{"rows":3,"classes":{"match":2,"silent_miss":1}}}}'
mkdir -p "$t/c"
stdjson 2 | sed "s|\"strings\":|\"bytes\":$kind,\"strings\":|" >"$t/c/std.json"
"$t/benchcmp" std-ratchet -counts "$t/c/std.json" -baseline "$t/two.json" -update >/dev/null
stdjson 3 >"$t/c/std.json"
BENCH_REASONS=$t/real BENCH_STD_BASELINE="$t/two.json" scripts/ci/bench-step.sh scripts/ci/bench-std.sh "$t/c" "$t/benchcmp" >"$t/log" 2>&1 && die "a kind that was not measured passed"
for want in 'go/bytes whole: it is in the baseline, but it was not measured' 'go/strings whole: match 2 -> 3 (better)'; do
  grep -qF "  $want" <(sed -n '/^== why the bench failed$/,$p' "$t/log") || die "the reasons lack '$want': $(cat "$t/log")"
done
case "$(tail -n 1 "$t/log")" in "next: a count got worse or is gone"*) ;; *) die "a row that was not measured beside a better count does not say to stop: $(tail -n 1 "$t/log")" ;; esac
lost 'go/bytes whole: it is in the baseline, but it was not measured'
lost 'go/x: it is in the baseline of the base, but it is gone from the baseline of this change'
lost 'go/x calls: extra_context is in the baseline of the base, but gone from the baseline of this change'
lost 'go: it is in -langs, but it is neither in the baseline nor measured'

# a second check fails after it: the end of its log holds both, and a worse count says to stop
stdjson 1 >"$t/b/std.json"
step "$t/b" && die "a worse count passed"
end=$(sed -n '/^== why the bench failed$/,$p' "$t/log")
for want in 'go/strings whole: match 2 -> 3 (better)' 'go/strings whole: match 2 -> 1 (worse)'; do
  case "$end" in *"$want"*) ;; *) die "the end of the log lacks '$want': $end" ;; esac
done
case "$(tail -n 1 "$t/log")" in "next: a count got worse"*) ;; *) die "a worse count does not say to stop: $(tail -n 1 "$t/log")" ;; esac

# a step that fails with no count is named too, and keeps its status
rc=0
scripts/ci/bench-step.sh bash -c 'exit 7' >"$t/log" 2>&1 || rc=$?
[ "$rc" -eq 7 ] || die "the status of the step is $rc, want 7"
grep -q 'failed (exit 7) without a count line' "$t/log" || die "a failure without a count is not named: $(cat "$t/log")"

# the summary: the reasons first, then what the steps kept
printf 'kept table\n' >"$t/kept.md"
bench_summary_add "$t/kept.md"
[ ! -s "$t/summary" ] || die "a step wrote the summary before the last step"
scripts/ci/bench-reasons.sh >"$t/log" 2>&1 || die "bench-reasons failed"
[ "$(sed -n 1p "$t/summary")" = "## Why the bench failed" ] || die "the reasons are not at the top: $(cat "$t/summary")"
grep -q '(worse)' "$t/summary" || die "the summary lacks the worse count"
[ "$(tail -n 1 "$t/summary")" = "kept table" ] || die "what the steps kept is not after the reasons: $(cat "$t/summary")"
grep -q '(better)' "$t/log" || die "the log of the last step lacks the reasons"
cp "$t/summary" "$t/first"
scripts/ci/bench-reasons.sh >"$t/log" 2>&1 || die "a second bench-reasons failed"
cmp -s "$t/summary" "$t/first" || die "a second run added to the summary"
echo "bench-reasons_test: ok" >&2
