#!/usr/bin/env bash
# Checks scripts/ci/bench-calls.sh with a `make` that writes the files of a measurement (the real one is checked by CI: it needs rivus-bench and the Dart SDK):
# a good measurement passes; no row, a language with no row, a class that is not known, counts of calls.json that differ from the rows, and a second run
# that differs (BENCH_CALLS_REPEAT=1) fail. The ratchet is checked with a baseline of its own (BENCH_CALLS_BASELINE): the same counts pass and name the languages
# and the lines compared; a worse count, a better count, a language that is not in the baseline and a baseline that is worse than the base's fail. Usage: scripts/ci/bench-calls_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-calls-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
# the fake make: MODE chooses what it writes into BENCH_OUT (the argument BENCH_OUT=<dir>); a counter file lets the second run differ
cat > "$t/bin/make" <<'FAKE'
#!/usr/bin/env bash
out=${2#BENCH_OUT=}
mkdir -p "$out"
n=$(cat "$FAKE_COUNT" 2>/dev/null || echo 0); echo $((n + 1)) > "$FAKE_COUNT"
h='lang\tfixture\tsite\tcallee\timplicit\tclass\tdetail\n'
go='go\tf\ta.go:1:1\tb\tfalse\tedge\tvalue\ngo\tf\ta.go:2:1\tc\tfalse\tsilent_miss\t\n'
dart='dart\tf\ta.dart:1:1\tb\ttrue\timplicit_no_edge\t\ndart\tf\ta.dart:2:1\tb\tfalse\textra\t\ndart\tf\ta.dart:3:1\tb\tfalse\textra_unprobed\t\n'
go_ctx='go\tf\ta.go:3:1\td\tfalse\textra\tcontext,value\n'
gj='"go":{"lines":2,"edge":1,"silent_miss":1}'
dj='"dart":{"lines":1,"implicit_no_edge":1,"extra":1,"extra_unprobed":1}'
case $MODE in
  ok) printf "$h$go$dart" > "$out/calls.tsv"; echo "{$gj,$dj}" > "$out/calls.json" ;;
  norows) printf "$h" > "$out/calls.tsv"; echo "{}" > "$out/calls.json" ;;
  nodart) printf "$h$go" > "$out/calls.tsv"; echo "{$gj}" > "$out/calls.json" ;;
  badclass) printf "$h$go${dart/implicit_no_edge/weird}" > "$out/calls.tsv"; echo "{$gj,$dj}" > "$out/calls.json" ;;
  ctx) printf "$h$go$go_ctx$dart" > "$out/calls.tsv"; echo '{"go":{"lines":2,"edge":1,"silent_miss":1,"extra":1,"extra_context":1},'"$dj}" > "$out/calls.json" ;;
  badjson) printf "$h$go$dart" > "$out/calls.tsv"; echo "{$gj,${dj/\"implicit_no_edge\":1/\"implicit_no_edge\":2}}" > "$out/calls.json" ;;
  differ) printf "$h$go$dart" > "$out/calls.tsv"; [ "$n" -ge 1 ] && printf 'go\tf\ta.go:3:1\td\tfalse\textra\t\n' >> "$out/calls.tsv"
    if [ "$n" -ge 1 ]; then echo '{"go":{"lines":2,"edge":1,"silent_miss":1,"extra":1},'"$dj}" > "$out/calls.json"; else echo "{$gj,$dj}" > "$out/calls.json"; fi ;;
esac
echo "# summary" > "$out/calls-summary.md"
FAKE
chmod +x "$t/bin/make"
base='{"go":{"silent_miss":1,"implicit_no_edge":0,"edge":1,"implicit_edge":0},"dart":{"silent_miss":0,"implicit_no_edge":1,"edge":0,"implicit_edge":0}}'
echo "$base" > "$t/baseline.json"
run() { # run <mode> [env...]
  local mode=$1; shift
  rm -f "$t/count"; rm -rf "$t/out"
  env PATH="$t/bin:$PATH" MODE="$mode" FAKE_COUNT="$t/count" BENCH_LANGS=go,dart BENCH_CALLS_BASELINE="$t/baseline.json" "$@" scripts/ci/bench-calls.sh "$t/out" >"$t/log" 2>&1
}
run ok || { cat "$t/log"; die "a good measurement failed"; }
# extra_context is a part of extra: the counts of calls.json have it, and the rows do not have a class of that name
run ctx || { cat "$t/log"; die "a measurement with context extras failed"; }
run ok BENCH_CALLS_REPEAT=1 || { cat "$t/log"; die "a good measurement failed with BENCH_CALLS_REPEAT"; }
[ "$(cat "$t/count")" = 2 ] || die "BENCH_CALLS_REPEAT did not run the measurement twice"
for m in norows nodart badclass badjson; do
  ! run "$m" || die "$m passed"
done
# the unclassified row must be the reason (not the counts of calls.json) and be shown
! run badclass || die "badclass passed"
grep -q "not classified" "$t/log" && grep -q "weird" "$t/log" || { cat "$t/log"; die "badclass did not fail for the unclassified row"; }
! run differ BENCH_CALLS_REPEAT=1 || die "two different runs passed"
grep -q 'not deterministic' "$t/log" || { cat "$t/log"; die "no message for two different runs"; }
grep -q 'go: 2 lines' "$t/out/calls-summary.md" && grep -q 'dart: 1 lines' "$t/out/calls-summary.md" || { cat "$t/out/calls-summary.md"; die "calls-summary.md does not say the languages and the lines compared"; }
# the ratchet: a baseline that is worse than the measurement (the measurement got better), better than it (it got worse), and one with a language missing
! run ok BENCH_CALLS_BASELINE=/dev/null || die "an empty baseline passed"
echo "${base/\"silent_miss\":1/\"silent_miss\":0}" > "$t/b-worse.json"   # go: silent_miss 0 -> 1 in the measurement: worse
! run ok BENCH_CALLS_BASELINE="$t/b-worse.json" || die "a worse silent_miss passed"
grep -q 'go: silent_miss 0 -> 1 (worse)' "$t/out/calls-summary.md" || { cat "$t/out/calls-summary.md"; die "calls-summary.md does not give the reason (worse)"; }
echo "${base/\"silent_miss\":1/\"silent_miss\":2}" > "$t/b-better.json"
! run ok BENCH_CALLS_BASELINE="$t/b-better.json" || die "a better silent_miss passed without the baseline updated"
grep -q 'go: silent_miss 2 -> 1 (better)' "$t/out/calls-summary.md" || { cat "$t/out/calls-summary.md"; die "calls-summary.md does not give the reason (better)"; }
echo '{"go":{"silent_miss":1,"implicit_no_edge":0,"edge":1,"implicit_edge":0}}' > "$t/b-nodart.json"
! run ok BENCH_CALLS_BASELINE="$t/b-nodart.json" || die "a language that is not in the baseline passed"
# the baseline against the one of the base (the baseline of the change matches the measurement, so only this check can fail)
run ok BENCH_CALLS_BASE_BASELINE="$t/baseline.json" || { cat "$t/log"; die "the same baseline as the base's failed"; }
run ok BENCH_CALLS_BASE_BASELINE="$t/b-better.json" || { cat "$t/log"; die "a baseline that is better than the base's failed"; }
! run ok BENCH_CALLS_BASE_BASELINE="$t/b-worse.json" || die "a baseline worse than the base's passed"
grep -q 'go: silent_miss 0 -> 1 (worse)' "$t/out/calls-summary.md" || { cat "$t/out/calls-summary.md"; die "calls-summary.md does not give the reason (worse than the base)"; }
run ok BENCH_CALLS_BASE_BASELINE="$t/b-worse.json" BENCH_CALLS_BASE_MODE=warn || { cat "$t/log"; die "a worse baseline failed in warn mode"; }
grep -q 'WARN' "$t/out/calls-summary.md" || die "no warning in warn mode"
# the base's baseline: "the base has none" (2) skips the comparison, a baseline that cannot be extracted (1) fails it. A git that fetches nothing and cannot archive
# stands for the second; an object that does not exist for the first (HEAD may be a merge commit, so the sha of the base is not fixed).
real_git=$(command -v git)
mkdir "$t/gitbin"
cat > "$t/gitbin/git" <<FAKE
#!/usr/bin/env bash
case "\$1" in
  fetch) exit 0 ;;
  cat-file) if [ "\${2:-}" = -t ]; then
      if [ -n "\${GIT_FAKE_EXTRACT_FAIL:-}" ]; then echo tree; exit 0; fi
      exit 128
    fi ;;
  archive) [ -n "\${GIT_FAKE_EXTRACT_FAIL:-}" ] && exit 1 ;;
esac
exec "$real_git" "\$@"
FAKE
chmod +x "$t/gitbin/git"
run ok PATH="$t/gitbin:$t/bin:$PATH" BASE_SHA=0123456789abcdef0123456789abcdef01234567 || { cat "$t/log"; die "a base without the baseline failed (it is skipped)"; }
grep -q 'calls-ratchet -base: skipped (the base commit' "$t/out/calls-summary.md" || { cat "$t/out/calls-summary.md"; die "a base without the baseline is not skipped"; }
! run ok PATH="$t/gitbin:$t/bin:$PATH" BASE_SHA=0123456789abcdef0123456789abcdef01234567 GIT_FAKE_EXTRACT_FAIL=1 || die "a baseline of the base that cannot be extracted passed"
grep -q 'calls-ratchet -base: FAIL (could not get' "$t/out/calls-summary.md" || { cat "$t/out/calls-summary.md"; die "an extraction that failed is not reported as FAIL"; }
echo "bench-calls_test: ok" >&2
