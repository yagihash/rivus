#!/usr/bin/env bash
# The measurement of the flow of values: rivus (./rivus, built by `make bench-flow`) on the fixtures of rivus-bench, compared with its ground truth.
# Usage: scripts/bench/flow.sh [output directory (default: bench-out)]
# Writes <dir>/rows.tsv (a line per row of the ground truth) and <dir>/summary.md (the counts, headed by the commit of rivus and the one of rivus-bench).
# The combos of rivus-bench (combos/<lang>/, v0.6.0: the syntax of a row inside a context) are measured after them (benchcmp combos): <dir>/combo-rows.tsv,
# <dir>/combo-calls.tsv (not with BENCH_FLOW_FLAGS=default), <dir>/combos.json, and a section of summary.md of their own (never added to the counts above; their ratchet, scripts/bench/combos-baseline.json, is checked by scripts/ci/bench-combos.sh).
# BENCH_COMBOS (default with): with measures the rows and then the combos; without measures the rows only (no combo file, no section of the combos); only measures
# the combos only (no rows.tsv: summary.md is the header and the section of the combos). CI measures the combos in a job of its own (scripts/ci/bench-combos-measure.sh),
# so that bench-flow keeps its time; a run by hand measures both in one run (the default).
# BENCH_ANALYSIS_DIR (optional): where the output of rivus analyze is kept.
# BENCH_FLOW_FLAGS=default measures without -numeric-taint and only the rows of type string (benchcmp -default-flags); the default (numeric) measures all rows with -numeric-taint.
# BENCH_LANGS (default go,dart; go,dart,rust measures Rust too, which needs the pinned nightly and the Rust extractor, see rust-lockfiles.sh) is the list of languages: a language that cannot be run here fails the run, it is never skipped. RIVUS_BENCH: see fetch.sh.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$ROOT"
out=${1:-bench-out}
langs=${BENCH_LANGS:-go,dart}
flow_flags=${BENCH_FLOW_FLAGS:-numeric}
case "$flow_flags" in
  numeric) flags_arg=(); flags_note="rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint (every row)" ;;
  default) flags_arg=(-default-flags); flags_note="rivus analyze -no-builtin-sources-sinks -no-project-rules (without -numeric-taint; only the rows of type string)" ;;
  *) echo "error: BENCH_FLOW_FLAGS must be numeric or default" >&2; exit 1 ;;
esac
combos=${BENCH_COMBOS:-with}
case "$combos" in
  with | without | only) ;;
  *) echo "error: BENCH_COMBOS must be with, without or only" >&2; exit 1 ;;
esac
# BENCH_COMBOS_DIR (default both): the direction of the combos to measure, arg, ret, xmod or async (CI measures each in a job of its own: scripts/ci/bench-combos-measure.sh)
combos_dir=${BENCH_COMBOS_DIR:-both}
source scripts/ci/combo-dirs.sh # combo_dirs_all: the one list of the directions
[[ $combos_dir == both || " $(combo_dirs_all | tr '\n' ' ') " == *" $combos_dir "* ]] || { echo "error: BENCH_COMBOS_DIR must be both or one of: $(combo_dirs_all | tr '\n' ' ')" >&2; exit 1; }
[ -x ./rivus ] || { echo "error: ./rivus is not built (make bench-flow builds it)" >&2; exit 1; }

bench=$(scripts/bench/fetch.sh)
bench_sha=$(git -C "$bench" rev-parse HEAD)
[ -z "$(git -C "$bench" status --porcelain 2>/dev/null)" ] || bench_sha="$bench_sha (with changes)"
rivus_sha=$(git rev-parse HEAD)
[ -z "$(git status --porcelain --untracked-files=no)" ] || rivus_sha="$rivus_sha (with changes)"

# Rust: make every Cargo.lock first (it is not in git; a cargo that makes it while rivus reads fails the run). Nothing is done for the other languages.
case ",$langs," in
  *,rust,*) "$ROOT/scripts/bench/rust-lockfiles.sh" "$bench" ;;
esac

# Dart: the extractor is made from this source (dart-extractor.sh) unless one is named; a rivus-dart on PATH is not used, it may be an old one and the
# counts then differ (benchcmp does not compile it: it says Dart was NOT run).
case ",$langs," in
  *,dart,*) RIVUS_DART_EXTRACTOR=$(scripts/bench/dart-extractor.sh); export RIVUS_DART_EXTRACTOR ;;
esac

mkdir -p "$out"
body=$(mktemp "${TMPDIR:-/tmp}/bench-summary.XXXXXX")
combos_body=$(mktemp "${TMPDIR:-/tmp}/bench-combos.XXXXXX")
trap 'rm -f "$body" "$combos_body"' EXIT
if [ "$combos" != only ]; then
  go run ./scripts/benchcmp ${BENCH_ANALYSIS_DIR:+-analysis-dir "$BENCH_ANALYSIS_DIR"} -bench "$bench" -rivus "$ROOT/rivus" -lang "$langs" ${flags_arg[@]+"${flags_arg[@]}"} -tsv "$out/rows.tsv" -summary "$body"
fi
# the combos: the calls are measured with the flags of the calls (rivusFlags), so only in the measurement with them (not with the default flags)
if [ "$combos" != without ]; then
  case "$flow_flags" in
    numeric) combos_calls=(-calls-tsv "$out/combo-calls.tsv") ;;
    default) combos_calls=(-calls=false) ;;
  esac
  go run ./scripts/benchcmp combos -bench "$bench" -rivus "$ROOT/rivus" -lang "$langs" -dir "$combos_dir" ${flags_arg[@]+"${flags_arg[@]}"} "${combos_calls[@]}" -tsv "$out/combo-rows.tsv" -json "$out/combos.json" -summary "$combos_body"
fi
{
  echo "# rivus: the flow of values"
  echo
  echo "- rivus: $rivus_sha"
  echo "- rivus-bench: $bench_sha"
  echo "- languages: $langs"
  # the Rust fixtures have code under #[cfg(target_arch = "x86_64")]: the numbers of Rust depend on the CPU (the 7 rows of inline-assembly-* fixtures differ between x86_64 and aarch64: asm! is not in the MIR of the other architecture); the baseline is the one of CI (Linux, x86_64)
  echo "- platform: $(uname -s)/$(uname -m)"
  echo "- flags: $flags_note"
  echo
  cat "$body"
  cat "$combos_body"
} > "$out/summary.md"
case "$combos" in
  with) echo "bench-flow: wrote $out/rows.tsv, $out/combos.json and $out/summary.md" >&2 ;;
  without) echo "bench-flow: wrote $out/rows.tsv and $out/summary.md (without the combos)" >&2 ;;
  only) echo "bench-flow: wrote $out/combos.json and $out/summary.md (the combos only)" >&2 ;;
esac
