#!/usr/bin/env bash
# Checks scripts/ci/bench-calls.sh with a `make` that writes the files of a measurement (the real one is checked by CI: it needs rivus-bench and the Dart SDK):
# a good measurement passes; no row, a language with no row, a class that is not known, counts of calls.json that differ from the rows, and a second run
# that differs (BENCH_CALLS_REPEAT=1) fail. Usage: scripts/ci/bench-calls_test.sh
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
gj='"go":{"lines":2,"edge":1,"silent_miss":1}'
dj='"dart":{"lines":1,"implicit_no_edge":1,"extra":1,"extra_unprobed":1}'
case $MODE in
  ok) printf "$h$go$dart" > "$out/calls.tsv"; echo "{$gj,$dj}" > "$out/calls.json" ;;
  norows) printf "$h" > "$out/calls.tsv"; echo "{}" > "$out/calls.json" ;;
  nodart) printf "$h$go" > "$out/calls.tsv"; echo "{$gj}" > "$out/calls.json" ;;
  badclass) printf "$h$go${dart/implicit_no_edge/weird}" > "$out/calls.tsv"; echo "{$gj,$dj}" > "$out/calls.json" ;;
  badjson) printf "$h$go$dart" > "$out/calls.tsv"; echo "{$gj,${dj/\"implicit_no_edge\":1/\"implicit_no_edge\":2}}" > "$out/calls.json" ;;
  differ) printf "$h$go$dart" > "$out/calls.tsv"; [ "$n" -ge 1 ] && printf 'go\tf\ta.go:3:1\td\tfalse\textra\t\n' >> "$out/calls.tsv"
    if [ "$n" -ge 1 ]; then echo '{"go":{"lines":2,"edge":1,"silent_miss":1,"extra":1},'"$dj}" > "$out/calls.json"; else echo "{$gj,$dj}" > "$out/calls.json"; fi ;;
esac
echo "# summary" > "$out/calls-summary.md"
FAKE
chmod +x "$t/bin/make"
run() { # run <mode> [env...]
  local mode=$1; shift
  rm -f "$t/count"; rm -rf "$t/out"
  env PATH="$t/bin:$PATH" MODE="$mode" FAKE_COUNT="$t/count" BENCH_LANGS=go,dart "$@" scripts/ci/bench-calls.sh "$t/out" >"$t/log" 2>&1
}
run ok || { cat "$t/log"; die "a good measurement failed"; }
run ok BENCH_CALLS_REPEAT=1 || { cat "$t/log"; die "a good measurement failed with BENCH_CALLS_REPEAT"; }
[ "$(cat "$t/count")" = 2 ] || die "BENCH_CALLS_REPEAT did not run the measurement twice"
for m in norows nodart badclass badjson; do
  ! run "$m" || die "$m passed"
done
! run differ BENCH_CALLS_REPEAT=1 || die "two different runs passed"
grep -q 'not deterministic' "$t/log" || { cat "$t/log"; die "no message for two different runs"; }
echo "bench-calls_test: ok" >&2
