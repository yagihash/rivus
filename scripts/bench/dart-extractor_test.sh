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
echo compiled >> "$FAKE_LOG"; printf '#!/bin/sh\n' > "$out"; chmod +x "$out"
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
# flow.sh, run from a copy of the repository with a fake rivus, rivus-bench and go: the extractor benchcmp gets is the compiled one, not the one on PATH.
r=$t/repo
mkdir -p "$r/scripts/bench" "$r/extractor/dart" "$t/bench"
cp scripts/bench/flow.sh scripts/bench/dart-extractor.sh "$r/scripts/bench/"
printf '#!/bin/sh\n' > "$r/rivus"
chmod +x "$r/rivus"
git -C "$r" init -q && git -C "$r" -c core.hooksPath=/dev/null -c user.name=t -c user.email=t@t commit -q --allow-empty -m t
git -C "$t/bench" init -q && git -C "$t/bench" -c core.hooksPath=/dev/null -c user.name=t -c user.email=t@t commit -q --allow-empty -m t
printf '#!/usr/bin/env bash\necho "$RIVUS_BENCH"\n' > "$r/scripts/bench/fetch.sh"; chmod +x "$r/scripts/bench/fetch.sh"
# fake go: `go run ./scripts/benchcmp ...` logs the extractor it was given; any other `go run` (extractor-hash) prints a hash.
cat > "$t/bin/go" <<'FAKE'
#!/usr/bin/env bash
case " $* " in *" ./scripts/benchcmp "*) echo "benchcmp $RIVUS_DART_EXTRACTOR" >> "$FAKE_LOG" ;; *) echo fakehash ;; esac
FAKE
: > "$t/log"
env -u RIVUS_DART_EXTRACTOR -u RUNNER_TEMP -u BENCH_CACHE -u BENCH_LANGS PATH="$t/bin:$PATH" FAKE_LOG="$t/log" TMPDIR="$t/tmp" RIVUS_BENCH="$t/bench" \
  bash "$r/scripts/bench/flow.sh" "$t/out" || die "flow.sh failed"
# flow.sh runs benchcmp twice (the rows of truth/<lang>, then the combos): every run has to get the compiled one
got=$(grep '^benchcmp ' "$t/log" | sort -u) && [ -n "$got" ] || die "flow.sh did not run benchcmp"
[ "$got" = "benchcmp $t/tmp/rivus-bench-cache/dart/rivus-dart" ] || die "flow.sh did not measure with the compiled extractor (a rivus-dart on PATH?): $got"
grep -qx compiled "$t/log" || die "flow.sh did not compile the extractor"
echo "dart-extractor_test: ok" >&2
