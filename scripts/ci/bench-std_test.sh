#!/usr/bin/env bash
# Checks scripts/ci/bench-std.sh with std.json files written here and a baseline of its own (BENCH_STD_BASELINE; the real measurement is checked by CI: it needs
# rivus-bench): the same counts pass and name the language, a language with no ground truth passes and says so, a worse count, a better one and a missing file fail, and
# a failure prints the measured counts. Usage: scripts/ci/bench-std_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-std-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
go build -o "$t/benchcmp" ./scripts/benchcmp
stdjson() { # stdjson <match>: a std.json with one kind of go measured, dart with no ground truth
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":["dart"],"flow":{"go":{"kinds":{"strings":{"total":{"rows":3,"classes":{}},"carries":{"whole":{"rows":3,"classes":{"match":%s,"silent_miss":1}}}}},"total":{"total":{"rows":3,"classes":{}},"carries":{}}}}}\n' "$1"
}
mkdir -p "$t/out"
stdjson 2 >"$t/out/std.json"
"$t/benchcmp" std-ratchet -counts "$t/out/std.json" -baseline "$t/baseline.json" -update >/dev/null
run() { # run <langs> [benchcmp]: runs the script on $t/out with a fresh summary.md
  echo "# summary" >"$t/out/summary.md"
  env -u BASE_SHA BENCH_LANGS="$1" BENCH_STD_BASELINE="$t/baseline.json" scripts/ci/bench-std.sh "$t/out" ${2:+"$2"} >"$t/log" 2>&1
}
run go,dart "$t/benchcmp" || { cat "$t/log"; die "the same counts failed"; }
grep -q 'go: 1 kinds, 3 flow rows' "$t/log" || die "a pass did not name go: $(cat "$t/log")"
grep -q 'dart: no ground truth' "$t/log" || die "a pass did not say that dart has no ground truth: $(cat "$t/log")"
grep -q '^## ラチェット(std-baseline.json)' "$t/out/summary.md" || die "summary.md has no section of the ratchet"
grep -q 'skipped (no BASE_SHA' "$t/out/summary.md" || die "the check against the base was not reported"
run go || { cat "$t/log"; die "the same counts failed (benchcmp built by the script)"; }
run rust "$t/benchcmp" && die "-langs rust with go measured passed"
stdjson 1 >"$t/out/std.json"
run go "$t/benchcmp" && die "a worse match passed"
grep -q 'go/strings whole: match 2 -> 1 (worse)' "$t/log" || die "the worse count is not named: $(cat "$t/log")"
grep -q 'the measured counts' "$t/log" || die "a failure did not print the measured counts"
stdjson 3 >"$t/out/std.json"
run go "$t/benchcmp" && die "a better match with the baseline not updated passed"
grep -q '(better)' "$t/log" || die "the better count is not named: $(cat "$t/log")"
rm "$t/out/std.json"
run go "$t/benchcmp" && die "a missing std.json passed"
echo "bench-std_test: ok" >&2
