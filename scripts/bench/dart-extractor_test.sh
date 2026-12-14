#!/usr/bin/env bash
# Checks scripts/bench/dart-extractor.sh with a fake dart and go: a rivus-dart on PATH is never used (it is compiled), a named one is used as it is,
# and on a runner the one of the cache is used; and that flow.sh measures with it (not with a rivus-dart on PATH). Usage: scripts/bench/dart-extractor_test.sh
source "$(dirname "$0")/../ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/dart-extractor-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
# fake dart: `pub get` does nothing; `compile exe ... -o X` writes X and logs the compile.
cat > "$t/bin/dart" <<'FAKE'
#!/usr/bin/env bash
[ "$1" = pub ] && exit 0
out=; while [ $# -gt 0 ]; do [ "$1" = -o ] && out=$2; shift; done
echo compiled >> "$FAKE_LOG"; printf '#!/bin/sh\necho "rivus_dart rivus.ir/3 source=fakehash"\n' > "$out"; chmod +x "$out"
FAKE
cat > "$t/bin/go" <<'FAKE'
#!/usr/bin/env bash
echo fakehash
FAKE
printf '#!/bin/sh\n' > "$t/bin/rivus-dart"
chmod +x "$t/bin/dart" "$t/bin/go" "$t/bin/rivus-dart"
run() { env -u RIVUS_DART_EXTRACTOR -u RUNNER_TEMP -u BENCH_CACHE PATH="$t/bin:$PATH" FAKE_LOG="$t/log" TMPDIR="$t/tmp" "$@" scripts/bench/dart-extractor.sh 2>/dev/null; }
mkdir "$t/tmp"; : > "$t/log"
got=$(run) || die "the script failed"
[ "$got" = "$t/tmp/rivus-bench-cache/dart/rivus-dart" ] || die "a rivus-dart on PATH was used, or the path is wrong: $got"
[ "$(cat "$t/log")" = compiled ] || die "the extractor was not compiled"
got=$(run RIVUS_DART_EXTRACTOR=/x/named) && [ "$got" = /x/named ] || die "a named extractor was not used as it is: $got"
[ "$(wc -l < "$t/log")" -eq 1 ] || die "a named extractor was compiled"
got=$(run RUNNER_TEMP="$t/tmp") && [ "$got" = "$t/tmp/rivus-bench-cache/dart/rivus-dart" ] || die "the cached extractor was not used on a runner: $got"
[ "$(wc -l < "$t/log")" -eq 1 ] || die "the cached extractor was compiled again"
# a restored extractor of another source (its hash differs) is not used: it is compiled again
printf '#!/bin/sh\necho "rivus_dart rivus.ir/3 source=oldhash"\n' > "$t/tmp/rivus-bench-cache/dart/rivus-dart"
got=$(run RUNNER_TEMP="$t/tmp") && [ "$got" = "$t/tmp/rivus-bench-cache/dart/rivus-dart" ] || die "the stale extractor was not replaced: $got"
[ "$(wc -l < "$t/log")" -eq 2 ] || die "a stale extractor of the cache was used without a compile"
[ "$("$t/tmp/rivus-bench-cache/dart/rivus-dart" --version)" = "rivus_dart rivus.ir/3 source=fakehash" ] || die "the stale extractor is still there"
# the IR version in front of the hash is not compared: the same hash with another version string is used as it is; another hash is compiled again
printf '#!/bin/sh\necho "rivus_dart rivus.ir/9 source=fakehash"\n' > "$t/tmp/rivus-bench-cache/dart/rivus-dart"
got=$(run RUNNER_TEMP="$t/tmp") && [ "$got" = "$t/tmp/rivus-bench-cache/dart/rivus-dart" ] || die "the extractor of another IR version was not used: $got"
[ "$(wc -l < "$t/log")" -eq 2 ] || die "an extractor of the same hash and another IR version was compiled again"
printf '#!/bin/sh\necho "rivus_dart rivus.ir/3 source=otherhash"\n' > "$t/tmp/rivus-bench-cache/dart/rivus-dart"
run RUNNER_TEMP="$t/tmp" >/dev/null || die "the script failed"
[ "$(wc -l < "$t/log")" -eq 3 ] || die "an extractor of another hash was not compiled again"
# an extractor that prints no version is compiled again
printf '#!/bin/sh\nexit 1\n' > "$t/tmp/rivus-bench-cache/dart/rivus-dart"
run RUNNER_TEMP="$t/tmp" >/dev/null || die "the script failed"
[ "$(wc -l < "$t/log")" -eq 4 ] || die "an extractor with no version was used"
# flow.sh, run from a copy of the repository with a fake rivus, rivus-bench and go: the extractor benchcmp gets is the compiled one, not the one on PATH.
r=$t/repo
mkdir -p "$r/scripts/bench" "$r/extractor/dart" "$t/bench"
cp scripts/bench/flow.sh scripts/bench/dart-extractor.sh "$r/scripts/bench/"
mkdir -p "$r/scripts/ci"; cp scripts/ci/combo-dirs.sh "$r/scripts/ci/"
printf '#!/bin/sh\n' > "$r/rivus"
chmod +x "$r/rivus"
git -C "$r" init -q && git -C "$r" -c core.hooksPath=/dev/null -c user.name=t -c user.email=t@t commit -q --allow-empty -m t
git -C "$t/bench" init -q && git -C "$t/bench" -c core.hooksPath=/dev/null -c user.name=t -c user.email=t@t commit -q --allow-empty -m t
printf '#!/usr/bin/env bash\necho "$RIVUS_BENCH"\n' > "$r/scripts/bench/fetch.sh"; chmod +x "$r/scripts/bench/fetch.sh"
# fake go: `go run ./scripts/benchcmp ...` logs the extractor it was given (and `combos` for the measurement of the combos); any other `go run`
# (extractor-hash) prints a hash.
cat > "$t/bin/go" <<'FAKE'
#!/usr/bin/env bash
case " $* " in
  *" ./scripts/benchcmp combos "*) echo "benchcmp combos $RIVUS_DART_EXTRACTOR" >> "$FAKE_LOG" ;;
  *" ./scripts/benchcmp "*) echo "benchcmp $RIVUS_DART_EXTRACTOR" >> "$FAKE_LOG" ;;
  *) echo fakehash ;;
esac
FAKE
: > "$t/log"
env -u RIVUS_DART_EXTRACTOR -u RUNNER_TEMP -u BENCH_CACHE -u BENCH_LANGS PATH="$t/bin:$PATH" FAKE_LOG="$t/log" TMPDIR="$t/tmp" RIVUS_BENCH="$t/bench" \
  bash "$r/scripts/bench/flow.sh" "$t/out" || die "flow.sh failed"
# flow.sh runs benchcmp more than once (the rows, then the combos): every run must get the compiled extractor.
want=$t/tmp/rivus-bench-cache/dart/rivus-dart
grep -qx "benchcmp $want" "$t/log" || die "flow.sh did not measure the rows with the compiled extractor (a rivus-dart on PATH?): $(grep '^benchcmp ' "$t/log")"
grep -qx "benchcmp combos $want" "$t/log" || die "flow.sh did not measure the combos with the compiled extractor (a rivus-dart on PATH?): $(grep '^benchcmp ' "$t/log")"
bad=$(grep '^benchcmp ' "$t/log" | grep -vx -e "benchcmp $want" -e "benchcmp combos $want") && die "a benchcmp run of flow.sh did not get the compiled extractor: $bad"
grep -qx compiled "$t/log" || die "flow.sh did not compile the extractor"
echo "dart-extractor_test: ok" >&2
