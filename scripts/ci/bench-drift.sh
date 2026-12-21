#!/usr/bin/env bash
# A step of the job bench. Usage: scripts/ci/bench-drift.sh
# It counts the violations of the three invariants between `rivus index` and `rivus analyze -graph` (internal/graphcheck) over the fixtures of rivus-bench that have a ground truth
# (`benchcmp drift`), for the languages of BENCH_LANGS, and fails when a count is above the one recorded in scripts/bench/drift/bench.json. A count below the record is printed
# ("lower the baseline"): lower the record in the same change. The counts of the fixtures of testdata are a test of cmd/rivus (graph_drift_test.go), not this.
source "$(dirname "$0")/lib.sh"
export BENCH_LANGS=${BENCH_LANGS:-go,dart,rust}
# The list of violations (-v) is kept in $1/drift.json (default: bench-out/flow, which the job uploads as the artifact bench-flow-<lang>: the drift runs in the job with `flow`).
out=${1:-bench-out/flow}
mkdir -p "$out"
work=$(mktemp -d "$TMP_DIR/bench-drift.XXXXXX")
trap 'rm -rf "$work"' EXIT
make build
bench=$(scripts/bench/fetch.sh)
# Dart: the extractor is made from this source (as bench-std-measure.sh does)
case ",$BENCH_LANGS," in
  *,dart,*) RIVUS_DART_EXTRACTOR=$(scripts/bench/dart-extractor.sh); export RIVUS_DART_EXTRACTOR ;;
esac
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
st=0
"$benchcmp" drift -bench "$bench" -rivus "$ROOT/rivus" -lang "$BENCH_LANGS" -v -json "$out/drift.json" -baseline scripts/bench/drift/bench.json -md "$out/drift.md" || st=$?
# the block for the `## CI measurements` of the pull request, to the job summary too (it is in the log already: benchcmp prints it)
if [ -n "${GITHUB_STEP_SUMMARY:-}" ] && [ -s "$out/drift.md" ]; then cat "$out/drift.md" >>"$GITHUB_STEP_SUMMARY"; fi
exit "$st"
