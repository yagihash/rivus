#!/usr/bin/env bash
# Checks scripts/ci/bench-axes.sh with axes.json files written here and a baseline of its own (BENCH_AXES_BASELINE; the real measurement is checked by CI: it needs
# rivus-bench and the Dart SDK): the same counts pass and name the language; a worse count, a better one, a language that is not in the baseline and a missing file fail,
# and a failure prints the measured counts. The output goes to the end of summary.md. Usage: scripts/ci/bench-axes_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-axes-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
go build -o "$t/benchcmp" ./scripts/benchcmp
axes() { # axes <match>: an axes.json with one fixture of go measured
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"ctx--local":{"rows":3,"classes":{"match":%s,"silent_miss":1,"control_ok":1}}},"total":{"rows":3,"classes":{}}}},"axes":{"go":{}},"fixtures":{"go":{}}}\n' "$1"
}
mkdir -p "$t/out"
axes 2 >"$t/out/axes.json"
"$t/benchcmp" axes-ratchet -counts "$t/out/axes.json" -baseline "$t/baseline.json" -update >/dev/null
run() { # run <langs> [benchcmp]: runs the script on $t/out with a fresh summary.md
  echo "# summary" >"$t/out/summary.md"
  env -u BASE_SHA BENCH_LANGS="$1" BENCH_AXES_BASELINE="$t/baseline.json" scripts/ci/bench-axes.sh "$t/out" ${2:+"$2"} >"$t/log" 2>&1
}
run go "$t/benchcmp" || { cat "$t/log"; die "the same counts failed"; }
grep -q 'go: 1 fixtures, 3 flow rows' "$t/log" || die "a pass did not name go: $(cat "$t/log")"
grep -q '^## ラチェット(baselines/axes)' "$t/out/summary.md" || die "summary.md has no section of the ratchet"
grep -q 'skipped (no BASE_SHA' "$t/out/summary.md" || die "the check against the base was not reported"
# benchcmp is built by the script when it is not given
run go || { cat "$t/log"; die "the same counts failed (benchcmp built by the script)"; }
run rust "$t/benchcmp" && die "-langs rust with go measured passed"
axes 1 >"$t/out/axes.json"
run go "$t/benchcmp" && die "a worse match passed"
grep -q 'go/ctx--local flow: match 2 -> 1 (worse)' "$t/log" || die "the worse count is not named: $(cat "$t/log")"
grep -q 'the measured counts' "$t/log" || die "a failure did not print the measured counts"
grep -q '"match": 1' "$t/out/summary.md" || die "the measured counts are not in summary.md"
axes 3 >"$t/out/axes.json"
run go "$t/benchcmp" && die "a better match with the baseline not updated passed"
grep -q '(better)' "$t/log" || die "the better count is not named: $(cat "$t/log")"
axes 2 >"$t/out/axes.json"
rm "$t/out/axes.json"
run go "$t/benchcmp" && die "a missing axes.json passed"
echo "bench-axes_test: ok" >&2
