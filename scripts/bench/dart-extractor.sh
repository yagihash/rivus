#!/usr/bin/env bash
# Prints the path of the Dart extractor to measure with (used by flow.sh and calls.sh as RIVUS_DART_EXTRACTOR): one that is made from the source of this rivus.
# $RIVUS_DART_EXTRACTOR, when set, is used as it is. A `rivus-dart` on PATH is NEVER used: it may be of an older source (another IR schema), and the counts then differ.
# On a runner (RUNNER_TEMP set), the one in BENCH_CACHE/dart/rivus-dart (compiled by an earlier call of this job, or restored from the cache of the workflow) is used
# only when the hash of the source it was compiled from (`--version`) is the hash of this checkout; a stale one is compiled again.
# Usage: scripts/bench/dart-extractor.sh   (the path on stdout, the compiler's output on stderr)
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$ROOT"
if [ -n "${RIVUS_DART_EXTRACTOR:-}" ]; then echo "$RIVUS_DART_EXTRACTOR"; exit 0; fi
exe=${BENCH_CACHE:-${RUNNER_TEMP:-${TMPDIR:-/tmp}}/rivus-bench-cache}/dart/rivus-dart
hash=$(go run ./scripts/extractor-hash dart)
if [ -n "${RUNNER_TEMP:-}" ] && [ -x "$exe" ]; then
  if [ "$("$exe" --version 2>/dev/null)" = "rivus_dart rivus.ir/3 source=$hash" ]; then echo "$exe"; exit 0; fi
  echo "dart-extractor.sh: $exe is not of this source: compiled again" >&2
  rm -f "$exe"
fi
mkdir -p "$(dirname "$exe")"
(cd extractor/dart && dart pub get --enforce-lockfile >&2 \
  && dart compile exe "-DRIVUS_SRC_HASH=$hash" bin/rivus_dart.dart -o "$exe" >&2)
echo "$exe"
