#!/usr/bin/env bash
# Checks scripts/bench/dart-extractor.sh with a fake dart and go: a rivus-dart on PATH is never used (it is compiled), a named one is used as it is,
# and on a runner the one of the cache is used. Usage: scripts/bench/dart-extractor_test.sh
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
echo "dart-extractor_test: ok" >&2
