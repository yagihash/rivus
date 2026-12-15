#!/usr/bin/env bash
# A step of the job bench. Usage: scripts/ci/bench-std-measure.sh [output directory (default: bench-out/std)]
# It measures the standard-library functions of rivus-bench (stdlib/<lang>: one call of one std function per fixture) with `benchcmp std` and checks their ratchet
# (scripts/ci/bench-std.sh against scripts/bench/baselines/std; in a pull request against the base's too). The output directory gets std.json, rows.tsv and
# summary.md, measured with the flags of bench-flow (with -numeric-taint: a derived row is an int). BENCH_LANGS lists the languages; one that the checkout has no
# stdlib/ tree for is reported as having no ground truth and not measured. On a push to main ci.yml keeps the directory as an artifact and pages.yml builds the site
# from it (scripts/ci/pages-merge.sh): Pages measures nothing.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/std}
rm -rf "$out"
mkdir -p "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart,rust}
work=$(mktemp -d "$TMP_DIR/bench-std-measure.XXXXXX")
trap 'rm -rf "$work"' EXIT
make build
bench=$(scripts/bench/fetch.sh)
# Dart: the extractor is made from this source (as bench-programs-measure.sh does)
case ",$BENCH_LANGS," in
  *,dart,*) RIVUS_DART_EXTRACTOR=$(scripts/bench/dart-extractor.sh); export RIVUS_DART_EXTRACTOR ;;
esac
# built first and then run (see bench-flow.sh: the messages of the go command must not mix into summary.md)
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
"$benchcmp" std -bench "$bench" -rivus "$ROOT/rivus" -lang "$BENCH_LANGS" -tsv "$out/rows.tsv" -json "$out/std.json" -summary "$work/body.md"
{
  printf '# rivus: the std functions of rivus-bench\n\n- rivus: %s\n- rivus-bench: %s\n- languages: %s\n- platform: %s/%s\n- flags: rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint\n\n' \
    "$(git rev-parse HEAD)" "$(git -C "$bench" rev-parse HEAD)" "$BENCH_LANGS" "$(uname -s)" "$(uname -m)"
  cat "$work/body.md"
} >"$out/summary.md"
cat "$out/summary.md" >&2
need_nonzero "std flow rows classified" "$(awk 'NR > 1 { n++ } END { print n + 0 }' "$out/rows.tsv")"
# what the numbers of the baseline are made of: the rows that are not match or control_ok
{ echo "== std rows that are not match or control_ok"; awk -F'\t' 'NR > 1 && $11 != "match" && $11 != "control_ok" { print $1, $2, $3, $6, $11, $12 }' "$out/rows.tsv"; } >&2
scripts/ci/bench-std.sh "$out" "$benchcmp"
