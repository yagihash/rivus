#!/usr/bin/env bash
# Checks scripts/ci/bench-combos.sh with a combos.json written here and a baseline of its own (BENCH_COMBOS_BASELINE; the real measurement is checked by
# CI: it needs rivus-bench and the Dart SDK): the same counts pass and name the language; a worse count, a better one, a language that is not in the
# baseline and a missing combos.json fail, and a failure prints the measured counts; a language with no ground truth of the combos passes. The output
# goes to the end of summary.md. Usage: scripts/ci/bench-combos_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-combos-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
test_benchcmp "$t/benchcmp"
combos() { # combos <match of go/call>: a combos.json with go measured and rust without a ground truth
  printf '{"rivus_flags":[],"languages":["go"],"no_truth":["rust","rust:ret","go:ret","rust:xmod","go:xmod","rust:async","go:async","rust:dyn","go:dyn","rust:nest","rust:try","go:nest","go:try"],"flow":{"go":{"rows":3,"total":{},"contexts":{"call":{"rows":3,"classes":{"match":%s,"silent_miss":1}}}}},"calls":{"go":{"total":{"lines":2,"edge":2,"extra":1},"contexts":{"call":{"lines":2,"edge":2}}}},"out_of_scope":{"go":0}}\n' "$1"
}
mkdir -p "$t/out"
combos 2 >"$t/out/combos.json"
"$t/benchcmp" combos-ratchet -counts "$t/out/combos.json" -baseline "$t/baseline.json" -update >/dev/null
run() { # run <langs> [benchcmp]: runs the script on $t/out with a fresh summary.md
  echo "# summary" >"$t/out/summary.md"
  env -u BASE_SHA BENCH_LANGS="$1" BENCH_COMBOS_BASELINE="$t/baseline.json" scripts/ci/bench-combos.sh "$t/out" ${2:+"$2"} >"$t/log" 2>&1
}
run go "$t/benchcmp" || { cat "$t/log"; die "the same counts failed"; }
grep -q 'go: 1 contexts, 3 flow rows, 2 calls lines' "$t/log" || die "a pass did not name go: $(cat "$t/log")"
grep -q '^## Ratchet (baselines/combos)' "$t/out/summary.md" || die "summary.md has no section of the ratchet"
grep -q 'skipped (no BASE_SHA' "$t/out/summary.md" || die "the check against the base was not reported"
# benchcmp is built by the script when it is not given
run go || { cat "$t/log"; die "the same counts failed (benchcmp built by the script)"; }
run rust "$t/benchcmp" && die "-langs rust with go measured passed"
combos 1 >"$t/out/combos.json"
run go "$t/benchcmp" && die "a worse match passed"
grep -q 'go/call flow: match 2 -> 1 (worse)' "$t/log" || die "the worse count is not named: $(cat "$t/log")"
grep -q 'the measured counts' "$t/log" || die "a failure did not print the measured counts"
grep -q '"match": 1' "$t/out/summary.md" || die "the measured counts are not in summary.md"
combos 3 >"$t/out/combos.json"
run go "$t/benchcmp" && die "a better match with the baseline not updated passed"
grep -q '(better)' "$t/log" || die "the better count is not named: $(cat "$t/log")"
# a language with no ground truth of the combos is said, not failed
printf '{"rivus_flags":[],"languages":[],"no_truth":["rust","rust:ret","rust:xmod","rust:async","rust:dyn","rust:nest","rust:try"],"flow":{},"calls":{},"out_of_scope":{}}\n' >"$t/out/combos.json"
run rust "$t/benchcmp" || { cat "$t/log"; die "rust without a ground truth failed"; }
grep -q 'rust: no ground truth' "$t/log" || die "rust without a ground truth is not said: $(cat "$t/log")"
rm "$t/out/combos.json"
run go "$t/benchcmp" && die "a missing combos.json passed"
# BENCH_FLOW_FLAGS=default: a combos.json of the default flags (no calls) is checked against the side flow_default; a language without rows of type string passes
combos 2 >"$t/out/combos.json"
"$t/benchcmp" combos-ratchet -counts "$t/out/combos.json" -baseline "$t/baseline.json" -update >/dev/null
defcombos() { # defcombos <match of go/call>: a combos.json of the default flags with go measured and dart without rows of type string
  printf '{"rivus_flags":[],"languages":["dart","go"],"no_truth":["dart:ret","go:ret","dart:xmod","go:xmod","dart:async","go:async","dart:dyn","go:dyn","dart:nest","dart:try","go:nest","go:try"],"flow":{"dart":{"rows":0,"total":{},"contexts":{}},"go":{"rows":2,"total":{},"contexts":{"call":{"rows":2,"classes":{"match":%s}}}}},"calls":null,"out_of_scope":{"go":3,"dart":1}}\n' "$1"
}
defcombos 2 >"$t/out/combos.json"
"$t/benchcmp" combos-ratchet -default-flags -counts "$t/out/combos.json" -baseline "$t/baseline.json" -update >/dev/null
run_def() { # run_def <langs>: run with BENCH_FLOW_FLAGS=default
  echo "# summary" >"$t/out/summary.md"
  env -u BASE_SHA BENCH_FLOW_FLAGS=default BENCH_LANGS="$1" BENCH_COMBOS_BASELINE="$t/baseline.json" scripts/ci/bench-combos.sh "$t/out" "$t/benchcmp" >"$t/log" 2>&1
}
run_def go,dart || { cat "$t/log"; die "the same counts of the default flags failed"; }
grep -q 'go: 1 contexts, 2 flow rows of type string' "$t/log" || die "a pass of the default flags did not name go: $(cat "$t/log")"
grep -q 'dart: no row of type string' "$t/log" || die "dart without rows of type string is not said: $(cat "$t/log")"
grep -q '^## Ratchet (baselines/combos, default flags)' "$t/out/summary.md" || die "summary.md has no section of the ratchet of the default flags"
defcombos 1 >"$t/out/combos.json"
run_def go && die "a worse match of the default flags passed"
grep -q 'go/call flow_default: match 2 -> 1 (worse)' "$t/log" || die "the worse count of the default flags is not named: $(cat "$t/log")"
grep -q '"flow_default"' "$t/log" || die "a failure of the default flags did not print the measured counts"
# the side of -numeric-taint is still checked as before
combos 2 >"$t/out/combos.json"
run go "$t/benchcmp" || { cat "$t/log"; die "the side of -numeric-taint failed with flow_default in the baseline"; }
# the return direction ("go:ret", rivus-bench v0.11.0) is a language of its own: a pass names it, and the same pass needs it reported (a run that measured
# only the argument direction of a language that has the other in the baseline fails)
retcombos() { # retcombos <match of go:ret/call>: go in both directions
  printf '{"rivus_flags":[],"languages":["go","go:ret"],"no_truth":["go:xmod","go:async","go:dyn","go:nest","go:try"],"flow":{"go":{"rows":3,"total":{},"contexts":{"call":{"rows":3,"classes":{"match":2,"silent_miss":1}}}},"go:ret":{"rows":4,"total":{},"contexts":{"call":{"rows":4,"classes":{"match":%s,"silent_miss":1}}}}},"calls":{"go":{"total":{"lines":2,"edge":2,"extra":1},"contexts":{"call":{"lines":2,"edge":2}}},"go:ret":{"total":{"lines":3,"edge":3,"extra":0},"contexts":{"call":{"lines":3,"edge":3}}}},"out_of_scope":{"go":0,"go:ret":0}}\n' "$1"
}
retcombos 3 >"$t/out/combos.json"
"$t/benchcmp" combos-ratchet -counts "$t/out/combos.json" -baseline "$t/baseline.json" -update >/dev/null
run go "$t/benchcmp" || { cat "$t/log"; die "the same counts of both directions failed"; }
grep -q 'go: 1 contexts, 3 flow rows' "$t/log" && grep -q 'go:ret: 1 contexts, 4 flow rows, 3 calls lines' "$t/log" || die "a pass did not name both directions: $(cat "$t/log")"
retcombos 2 >"$t/out/combos.json"
run go "$t/benchcmp" && die "a worse match of go:ret passed"
grep -q 'go:ret/call flow: match 3 -> 2 (worse)' "$t/log" || die "the worse count of go:ret is not named: $(cat "$t/log")"
combos 2 >"$t/out/combos.json"
run go "$t/benchcmp" && die "a measurement without go:ret passed while the baseline has it"
# a job of one direction (BENCH_COMBOS_DIR=arg|ret, as the matrix of bench in ci.yml): it checks that direction only, with the baseline of both
rundir() { # rundir <dir>: the script on $t/out for the direction, with a fresh summary.md
  echo "# summary" >"$t/out/summary.md"
  env -u BASE_SHA BENCH_LANGS=go BENCH_COMBOS_DIR="$1" BENCH_COMBOS_BASELINE="$t/baseline.json" scripts/ci/bench-combos.sh "$t/out" "$t/benchcmp" >"$t/log" 2>&1
}
retcombos 3 >"$t/out/combos.json"
jq '.flow |= with_entries(select(.key == "go")) | .calls |= with_entries(select(.key == "go")) | .out_of_scope |= with_entries(select(.key == "go")) | .languages = ["go"] | .no_truth = ["go:ret"]' "$t/out/combos.json" >"$t/arg.json"
jq '.flow |= with_entries(select(.key == "go:ret")) | .calls |= with_entries(select(.key == "go:ret")) | .out_of_scope |= with_entries(select(.key == "go:ret")) | .languages = ["go:ret"] | .no_truth = ["go"]' "$t/out/combos.json" >"$t/ret.json"
cp "$t/arg.json" "$t/out/combos.json"
rundir arg || { cat "$t/log"; die "the argument direction alone failed"; }
grep -q 'go: 1 contexts' "$t/log" || die "the argument job did not name go: $(cat "$t/log")"
rundir ret && die "the argument measurement passed as the return direction"
cp "$t/ret.json" "$t/out/combos.json"
rundir ret || { cat "$t/log"; die "the return direction alone failed"; }
grep -q 'go:ret: 1 contexts, 4 flow rows, 3 calls lines' "$t/log" || die "the return job did not name go:ret: $(cat "$t/log")"
rundir arg && die "the return measurement passed as the argument direction"
jq '.flow["go:ret"].contexts.call.classes.match = 2' "$t/ret.json" >"$t/out/combos.json"
rundir ret && die "a worse match of go:ret passed in its own job"
grep -q 'go:ret/call flow: match 3 -> 2 (worse)' "$t/log" || die "the worse count of go:ret is not named in its own job: $(cat "$t/log")"
# the other module ("go:xmod", rivus-bench v0.18.0, with the contexts xmod and xwork) is checked by a job of its own the same way
xmodcombos() { # xmodcombos <match of go:xmod/xmod>
  printf '{"rivus_flags":[],"languages":["go:xmod"],"no_truth":[],"flow":{"go:xmod":{"rows":3,"total":{},"contexts":{"xmod":{"rows":2,"classes":{"match":%s}},"xwork":{"rows":1,"classes":{"match":1}}}}},"calls":{"go:xmod":{"total":{"lines":3,"edge":3,"extra":0},"contexts":{"xmod":{"lines":2,"edge":2},"xwork":{"lines":1,"edge":1}}}},"out_of_scope":{"go:xmod":0}}\n' "$1"
}
xmodcombos 2 >"$t/out/combos.json"
"$t/benchcmp" combos-ratchet -counts "$t/out/combos.json" -baseline "$t/baseline.json" -update >/dev/null
rundir xmod || { cat "$t/log"; die "the other module alone failed"; }
grep -q 'go:xmod: 2 contexts, 3 flow rows, 3 calls lines' "$t/log" || die "the xmod job did not name go:xmod: $(cat "$t/log")"
rundir arg && die "the xmod measurement passed as the argument direction"
xmodcombos 1 >"$t/out/combos.json"
rundir xmod && die "a worse match of go:xmod passed in its own job"
grep -q 'go:xmod/xmod flow: match 2 -> 1 (worse)' "$t/log" || die "the worse count of go:xmod is not named: $(cat "$t/log")"
# a value that is not one direction as a whole is refused, though its words are directions
for bad in "arg ret" "ar" "arg
ret" "arg "; do
  rundir "$bad" && die "BENCH_COMBOS_DIR='$bad' passed"
  grep -q 'BENCH_COMBOS_DIR must be' "$t/log" || die "BENCH_COMBOS_DIR='$bad' was not refused by the check of the script: $(cat "$t/log")"
done
echo "bench-combos_test: ok" >&2
