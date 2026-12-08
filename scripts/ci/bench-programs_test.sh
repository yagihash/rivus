#!/usr/bin/env bash
# Checks scripts/ci/bench-programs.sh with programs.json files written here and a baseline of its own (BENCH_PROGRAMS_BASELINE; the real measurement is checked
# by CI: it needs rivus-bench and the Dart SDK): the same counts pass and name the language; a worse count, a better one, a language that is not in the
# baseline and a missing file fail, and a failure prints the measured counts; the default flags have their own side. The output goes to the end of
# summary.md. Usage: scripts/ci/bench-programs_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-programs-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
go build -o "$t/benchcmp" ./scripts/benchcmp
programs() { # programs <match>: a programs.json with one program of go measured
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"p":{"rows":3,"classes":{"match":%s,"silent_miss":1},"reasons":{}}},"total":{"rows":3,"classes":{},"reasons":{}}}},"calls":{"go":{"programs":{"p":{"lines":2,"edge":2}},"total":{"lines":2,"edge":2,"extra":1}}},"out_of_scope":{"go":0}}\n' "$1"
}
defprograms() { # defprograms <match>: the same of the default flags (no calls, no -numeric-taint)
  printf '{"rivus_flags":[],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"p":{"rows":2,"classes":{"match":%s},"reasons":{}}},"total":{"rows":2,"classes":{},"reasons":{}}}},"calls":null,"out_of_scope":{"go":1}}\n' "$1"
}
mkdir -p "$t/out/default"
programs 2 >"$t/out/programs.json"
defprograms 2 >"$t/out/default/programs.json"
"$t/benchcmp" programs-ratchet -counts "$t/out/programs.json" -baseline "$t/baseline.json" -update >/dev/null
"$t/benchcmp" programs-ratchet -default-flags -counts "$t/out/default/programs.json" -baseline "$t/baseline.json" -update >/dev/null
run() { # run <langs> [benchcmp]: runs the script on $t/out with a fresh summary.md
  echo "# summary" >"$t/out/summary.md"
  env -u BASE_SHA BENCH_LANGS="$1" BENCH_PROGRAMS_BASELINE="$t/baseline.json" scripts/ci/bench-programs.sh "$t/out" ${2:+"$2"} >"$t/log" 2>&1
}
run go "$t/benchcmp" || { cat "$t/log"; die "the same counts failed"; }
grep -q 'go: 1 programs, 3 flow rows, 2 calls lines' "$t/log" || die "a pass did not name go: $(cat "$t/log")"
grep -q 'go: 1 programs, 2 flow rows of type string' "$t/log" || die "a pass of the default flags did not name go: $(cat "$t/log")"
grep -q '^## ラチェット(programs-baseline.json)' "$t/out/summary.md" || die "summary.md has no section of the ratchet"
grep -q 'skipped (no BASE_SHA' "$t/out/summary.md" || die "the check against the base was not reported"
# benchcmp is built by the script when it is not given
run go || { cat "$t/log"; die "the same counts failed (benchcmp built by the script)"; }
run rust "$t/benchcmp" && die "-langs rust with go measured passed"
programs 1 >"$t/out/programs.json"
run go "$t/benchcmp" && die "a worse match passed"
grep -q 'go/p flow: match 2 -> 1 (worse)' "$t/log" || die "the worse count is not named: $(cat "$t/log")"
grep -q 'the measured counts' "$t/log" || die "a failure did not print the measured counts"
grep -q '"match": 1' "$t/out/summary.md" || die "the measured counts are not in summary.md"
programs 3 >"$t/out/programs.json"
run go "$t/benchcmp" && die "a better match with the baseline not updated passed"
grep -q '(better)' "$t/log" || die "the better count is not named: $(cat "$t/log")"
programs 2 >"$t/out/programs.json"
defprograms 1 >"$t/out/default/programs.json"
run go "$t/benchcmp" && die "a worse match of the default flags passed"
grep -q 'go/p flow_default: match 2 -> 1 (worse)' "$t/log" || die "the worse count of the default flags is not named: $(cat "$t/log")"
defprograms 2 >"$t/out/default/programs.json"
rm "$t/out/programs.json"
run go "$t/benchcmp" && die "a missing programs.json passed"
echo "bench-programs_test: ok" >&2
