#!/usr/bin/env bash
# The measurement of the calls: the call graph of rivus (./rivus, built by `make bench-calls`) on the fixtures of rivus-bench, compared with the calls of its ground truth (truth/<lang>/*.calls.jsonl).
# Usage: scripts/bench/calls.sh [output directory (default: bench-out)]
# Writes <dir>/calls.tsv (a line per call of the ground truth, and per extra edge), <dir>/calls-summary.md (the counts, headed by the commit of rivus and the one of rivus-bench) and <dir>/calls.json (the counts).
# BENCH_ANALYSIS_DIR (optional): where the flow measurement kept the output and the call graph of rivus analyze (-graph), read instead of running rivus again (scripts/ci/bench-flow.sh sets it).
# BENCH_LANGS (default go,dart; go,dart,rust measures Rust too, which needs the pinned nightly and the Rust extractor, see rust-lockfiles.sh) is the list of languages: a language that cannot be run here fails the run, it is never skipped. RIVUS_BENCH: see fetch.sh.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$ROOT"
out=${1:-bench-out}
langs=${BENCH_LANGS:-go,dart}
[ -x ./rivus ] || { echo "error: ./rivus is not built (make bench-calls builds it)" >&2; exit 1; }

bench=$(scripts/bench/fetch.sh)
bench_sha=$(git -C "$bench" rev-parse HEAD)
[ -z "$(git -C "$bench" status --porcelain 2>/dev/null)" ] || bench_sha="$bench_sha (with changes)"
rivus_sha=$(git rev-parse HEAD)
[ -z "$(git status --porcelain --untracked-files=no)" ] || rivus_sha="$rivus_sha (with changes)"

# Rust: make every Cargo.lock first (it is not in git; a cargo that makes it while rivus reads fails the run). Nothing is done for the other languages.
case ",$langs," in
  *,rust,*) "$ROOT/scripts/bench/rust-lockfiles.sh" "$bench" ;;
esac

# Dart: the extractor is compiled here unless one is named or is on PATH (benchcmp does not compile it: it says Dart was NOT run).
case ",$langs," in
  *,dart,*)
    if [ -z "${RIVUS_DART_EXTRACTOR:-}" ] && ! command -v rivus-dart >/dev/null 2>&1; then
      exe=${BENCH_CACHE:-${RUNNER_TEMP:-${TMPDIR:-/tmp}}/rivus-bench-cache}/dart/rivus-dart
      mkdir -p "$(dirname "$exe")"
      (cd extractor/dart && dart pub get --enforce-lockfile >&2 \
        && dart compile exe "-DRIVUS_SRC_HASH=$(cd "$ROOT" && go run ./scripts/extractor-hash dart)" bin/rivus_dart.dart -o "$exe" >&2)
      export RIVUS_DART_EXTRACTOR=$exe
    fi
    ;;
esac

mkdir -p "$out"
body=$(mktemp "${TMPDIR:-/tmp}/bench-calls-summary.XXXXXX")
trap 'rm -f "$body"' EXIT
go run ./scripts/benchcmp calls ${BENCH_ANALYSIS_DIR:+-analysis-dir "$BENCH_ANALYSIS_DIR"} -bench "$bench" -rivus "$ROOT/rivus" -lang "$langs" -tsv "$out/calls.tsv" -json "$out/calls.json" -summary "$body"
{
  echo "# rivus: the calls"
  echo
  echo "- rivus: $rivus_sha"
  echo "- rivus-bench: $bench_sha"
  echo "- languages: $langs"
  echo
  cat "$body"
} > "$out/calls-summary.md"
echo "bench-calls: wrote $out/calls.tsv, $out/calls.json and $out/calls-summary.md" >&2
