#!/usr/bin/env bash
# A step of the job bench (the part for the codegen set). Usage: scripts/ci/bench-codegen-measure.sh [output directory (default: bench-out/codegen)]
# It measures the codegen set of rivus-bench (codegen/<lang>: a value that goes through code that a tool wrote, `go generate` output, a Dart part file or a Rust macro, with a
# flow and its control that differ in one thing, v0.44.0) with `benchcmp codegen`, flow rows and calls rows, and checks its ratchet (scripts/ci/bench-codegen.sh against
# scripts/bench/baselines/codegen; in a pull request against the base's too). The output directory gets codegen.json, rows.tsv, calls.tsv and summary.md (with -numeric-taint,
# the flags of bench-flow). It is a part of the step of bench-small.sh in the job bench. ci.yml keeps the directory as the artifact bench-codegen-<lang> for a pull request
# and for a push to main, for scripts/bench/from-ci.sh and for Pages (pages-merge.sh puts it into codegen/). A measurement that classified no flow row or no calls row of a language fails.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/codegen}
rm -rf "$out"
mkdir -p "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
work=$(mktemp -d "$TMP_DIR/bench-codegen-measure.XXXXXX")
trap 'rm -rf "$work"' EXIT
make build
bench=$(scripts/bench/fetch.sh)
bench_sha=$(git -C "$bench" rev-parse HEAD)
rivus_sha=$(git rev-parse HEAD)
# Dart: the extractor is made from this source (as scripts/bench/flow.sh does)
case ",$BENCH_LANGS," in
  *,dart,*) RIVUS_DART_EXTRACTOR=$(scripts/bench/dart-extractor.sh); export RIVUS_DART_EXTRACTOR ;;
esac
# benchcmp is built first and then run (see bench-flow.sh: the messages of the go command must not mix into summary.md)
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
"$benchcmp" codegen -bench "$bench" -rivus "$ROOT/rivus" -lang "$BENCH_LANGS" -tsv "$out/rows.tsv" -calls-tsv "$out/calls.tsv" -json "$out/codegen.json" -summary "$work/body.md"
{
  printf '# rivus: the codegen set of rivus-bench\n\n- rivus: %s\n- rivus-bench: %s\n- languages: %s\n- platform: %s/%s\n- flags: rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint (every row)\n\n' "$rivus_sha" "$bench_sha" "$BENCH_LANGS" "$(uname -s)" "$(uname -m)"
  cat "$work/body.md"
} >"$out/summary.md"
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
cat "$out/summary.md" >&2
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  need_nonzero "codegen flow rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
  need_nonzero "codegen calls rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/calls.tsv")"
done
# the rows that were not told apart, and the calls that were missed, to the log (CI keeps no file of a pull request): what the numbers of the baseline are made of
{ echo "== flow rows that are silent_miss, uncertain_miss, false_positive or uncertain_false_positive (every row)"; awk -F'\t' '$15 == "silent_miss" || $15 == "uncertain_miss" || $15 == "false_positive" || $15 == "uncertain_false_positive"' "$out/rows.tsv" | cut -f1,2,7,12,13,14,15; } >&2
{ echo "== calls rows that are silent_miss or extra (the first 60 of each)"; for c in silent_miss extra; do first_calls_rows "$c" "$out/calls.tsv"; done; } >&2
scripts/ci/bench-codegen.sh "$out" "$benchcmp"
