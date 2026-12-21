#!/usr/bin/env bash
# Checks scripts/ci/bench-codegen.sh with codegen.json files written here and a baseline of its own (BENCH_CODEGEN_BASELINE; the real measurement is checked by CI: it needs
# rivus-bench and the Dart SDK): the same counts pass and name the language; a worse count, a better one, a language that is not in the baseline and a missing file fail,
# and a failure prints the measured counts. The output goes to the end of summary.md. Usage: scripts/ci/bench-codegen_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-codegen-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
test_benchcmp "$t/benchcmp"
codegen() { # codegen <match> <edge>: a codegen.json with one fixture of go measured
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"accessor--generate-func":{"rows":3,"classes":{"match":%s,"silent_miss":1,"control_ok":1}}},"total":{"rows":3,"classes":{}}}},"calls":{"go":{"programs":{"accessor--generate-func":{"lines":4,"edge":%s}},"total":{"lines":4,"edge":%s}}},"shapes":{"go":{}},"fixtures":{"go":{}}}\n' "$1" "$2" "$2"
}
mkdir -p "$t/out"
codegen 2 4 >"$t/out/codegen.json"
"$t/benchcmp" codegen-ratchet -counts "$t/out/codegen.json" -baseline "$t/baseline.json" -update >/dev/null
run() { # run <langs> [benchcmp]: runs the script on $t/out with a fresh summary.md
  echo "# summary" >"$t/out/summary.md"
  env -u BASE_SHA BENCH_LANGS="$1" BENCH_CODEGEN_BASELINE="$t/baseline.json" scripts/ci/bench-codegen.sh "$t/out" ${2:+"$2"} >"$t/log" 2>&1
}
run go "$t/benchcmp" || { cat "$t/log"; die "the same counts failed"; }
grep -q 'go: 1 fixtures, 3 flow rows, 4 calls lines' "$t/log" || die "a pass did not name go: $(cat "$t/log")"
grep -q '^## Ratchet (baselines/codegen)' "$t/out/summary.md" || die "summary.md has no section of the ratchet"
grep -q 'skipped (no BASE_SHA' "$t/out/summary.md" || die "the check against the base was not reported"
# benchcmp is built by the script when it is not given
run go || { cat "$t/log"; die "the same counts failed (benchcmp built by the script)"; }
run rust "$t/benchcmp" && die "-langs rust with go measured passed"
codegen 1 4 >"$t/out/codegen.json"
run go "$t/benchcmp" && die "a worse match passed"
grep -q 'go/accessor--generate-func flow: match 2 -> 1 (worse)' "$t/log" || die "the worse count is not named: $(cat "$t/log")"
grep -q 'the measured counts' "$t/log" || die "a failure did not print the measured counts"
grep -q '"match": 1' "$t/out/summary.md" || die "the measured counts are not in summary.md"
codegen 2 3 >"$t/out/codegen.json"
run go "$t/benchcmp" && die "a worse calls count passed"
grep -q 'go/accessor--generate-func calls: edge 4 -> 3 (worse)' "$t/log" || die "the worse calls count is not named: $(cat "$t/log")"
codegen 3 4 >"$t/out/codegen.json"
run go "$t/benchcmp" && die "a better match with the baseline not updated passed"
grep -q '(better)' "$t/log" || die "the better count is not named: $(cat "$t/log")"
rm "$t/out/codegen.json"
run go "$t/benchcmp" && die "a missing codegen.json passed"
echo "bench-codegen_test: ok" >&2
