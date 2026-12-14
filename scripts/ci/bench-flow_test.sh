#!/usr/bin/env bash
# Checks that scripts/ci/bench-flow.sh leaves the choice of the Dart extractor to scripts/bench/dart-extractor.sh: with a stale rivus-dart on PATH, make bench-flow and
# bench-calls get the extractor dart-extractor.sh made (the same one, compiled once), and a named $RIVUS_DART_EXTRACTOR is passed as it is.
# Fakes: make, go, dart and bench-calls.sh (the real measurements need rivus-bench and the Dart SDK: CI). Usage: scripts/ci/bench-flow_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-flow-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
r=$t/repo; mkdir -p "$t/bin" "$t/tmp" "$r/scripts/ci" "$r/scripts/bench" "$r/extractor/dart"
cp scripts/ci/bench-flow.sh scripts/ci/lib.sh "$r/scripts/ci/"
cp scripts/bench/dart-extractor.sh "$r/scripts/bench/"
# a stale extractor on PATH
printf '#!/bin/sh\necho "rivus_dart rivus.ir/3 source=oldhash"\n' > "$t/bin/rivus-dart"
cat > "$t/bin/dart" <<'FAKE'
#!/usr/bin/env bash
[ "$1" = pub ] && exit 0
out=; while [ $# -gt 0 ]; do [ "$1" = -o ] && out=$2; shift; done
echo compiled >> "$FAKE_LOG"; printf '#!/bin/sh\necho "rivus_dart rivus.ir/3 source=fakehash"\n' > "$out"; chmod +x "$out"
FAKE
cat > "$t/bin/go" <<'FAKE'
#!/usr/bin/env bash
case "$1" in
  build) out=; while [ $# -gt 0 ]; do [ "$1" = -o ] && out=$2; shift; done; printf '#!/bin/sh\nexit 0\n' > "$out"; chmod +x "$out" ;;
  *) echo fakehash ;;
esac
FAKE
cat > "$t/bin/make" <<'FAKE'
#!/usr/bin/env bash
echo "flow ${RIVUS_DART_EXTRACTOR-unset}" >> "$FAKE_LOG"
out=${2#BENCH_OUT=}; mkdir -p "$out"
printf 'lang\tx\ngo\ta\ndart\tb\n' > "$out/rows.tsv"; echo s > "$out/summary.md"
FAKE
printf '#!/bin/sh\necho "calls ${RIVUS_DART_EXTRACTOR-unset}" >> "$FAKE_LOG"\n' > "$r/scripts/ci/bench-calls.sh"
chmod +x "$t/bin/rivus-dart" "$t/bin/dart" "$t/bin/go" "$t/bin/make" "$r/scripts/ci/bench-calls.sh"
run() { # run [env...]
  : > "$t/log"
  (cd "$r" && env -u RIVUS_DART_EXTRACTOR -u RUNNER_TEMP -u BENCH_CACHE -u BASE_SHA -u BENCH_LANGS PATH="$t/bin:$PATH" FAKE_LOG="$t/log" TMPDIR="$t/tmp" BENCH_COMBOS=without "$@" \
    bash scripts/ci/bench-flow.sh "$t/out" >"$t/stdout" 2>&1) || { cat "$t/stdout"; die "bench-flow.sh failed"; }
}
want=$t/tmp/rivus-bench-cache/dart/rivus-dart
run
grep -qx "flow $want" "$t/log" || die "make bench-flow did not get the extractor of dart-extractor.sh: $(cat "$t/log")"
grep -qx "calls $want" "$t/log" || die "bench-calls did not get the extractor of dart-extractor.sh (a rivus-dart on PATH?): $(cat "$t/log")"
[ "$(grep -cx compiled "$t/log")" -eq 1 ] || die "the extractor was not compiled exactly once: $(cat "$t/log")"
# a named extractor is passed as it is, and nothing is compiled
run RIVUS_DART_EXTRACTOR=/x/named
grep -qx "calls /x/named" "$t/log" && grep -qx "flow /x/named" "$t/log" || die "a named extractor was not passed as it is: $(cat "$t/log")"
! grep -qx compiled "$t/log" || die "a named extractor was compiled over"
# no Dart in the languages: no extractor is chosen
run BENCH_LANGS=go
grep -qx "calls unset" "$t/log" && ! grep -qx compiled "$t/log" || die "an extractor was chosen without Dart: $(cat "$t/log")"
echo "bench-flow_test: ok" >&2
