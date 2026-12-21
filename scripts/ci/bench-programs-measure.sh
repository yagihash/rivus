#!/usr/bin/env bash
# A step of the job bench (the part for the programs). Usage: scripts/ci/bench-programs-measure.sh [output directory (default: bench-out/programs)]
# It measures the programs of rivus-bench (programs/<lang>: layers stacked, several sources and sinks in one program, v0.14.0) with `benchcmp programs`
# and checks their ratchet (scripts/ci/bench-programs.sh against scripts/bench/baselines/programs; in a pull request against the base's too). The
# output directory gets programs.json, rows.tsv, calls.tsv and summary.md (with -numeric-taint and the calls, the flags of bench-flow) and default/ with
# programs.json, rows.tsv and summary.md (the default flags: the rows of type string, no calls). It is a job of its own so that `bench-flow` keeps its time.
# On a push to main ci.yml keeps the directory as an artifact and pages.yml builds the site from it (scripts/ci/pages-merge.sh): Pages measures nothing.
# A measurement that classified no flow row or no calls row of a language fails.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/programs}
rm -rf "$out"
mkdir -p "$out/default"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
work=$(mktemp -d "$TMP_DIR/bench-programs-measure.XXXXXX")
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
header() { # header <flags note>
  printf '# rivus: the programs of rivus-bench\n\n- rivus: %s\n- rivus-bench: %s\n- languages: %s\n- platform: %s/%s\n- flags: %s\n\n' "$rivus_sha" "$bench_sha" "$BENCH_LANGS" "$(uname -s)" "$(uname -m)" "$1"
}
"$benchcmp" programs -bench "$bench" -rivus "$ROOT/rivus" -lang "$BENCH_LANGS" -tsv "$out/rows.tsv" -calls-tsv "$out/calls.tsv" -json "$out/programs.json" -summary "$work/body.md"
{ header "rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint (every row)"; cat "$work/body.md"; } >"$out/summary.md"
"$benchcmp" programs -default-flags -bench "$bench" -rivus "$ROOT/rivus" -lang "$BENCH_LANGS" -tsv "$out/default/rows.tsv" -json "$out/default/programs.json" -summary "$work/body-default.md"
{ header "rivus analyze -no-builtin-sources-sinks -no-project-rules (without -numeric-taint; only the rows of type string)"; cat "$work/body-default.md"; } >"$out/default/summary.md"
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
cat "$out/summary.md" >&2
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  need_nonzero "program flow rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
  need_nonzero "program calls rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/calls.tsv")"
  need_nonzero "program flow rows classified (default flags, $l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/default/rows.tsv")"
done
# the calls that were missed and the extra edges, to the log (CI keeps no file of a pull request): what the numbers of the baseline are made of
{ echo "== calls rows that are silent_miss or extra (the first 60 of each)"; for c in silent_miss extra; do first_calls_rows "$c" "$out/calls.tsv"; done; } >&2
{ echo "== flow rows that flow and were not found (the first 80)"; first_missed_flow_rows "$out/rows.tsv"; } >&2
# every uncertain_miss row with the uncertainties that made it so (kind@place/role, see Result.pathHits): whether each is of the flow or of another call on the same line
{ echo "== flow rows that are uncertain_miss, with their uncertainties (every flag set; every row)"; for f in rows.tsv default/rows.tsv; do echo "-- $f"; awk -F'\t' '$13 == "uncertain_miss"' "$out/$f" | cut -f1,3,4,9,10,16,18; done; } >&2
# precision and detection per language (the part of summary.md for the `## CI measurements` of the pull request), to the job summary too; a summary without it fails
metrics=$(awk '/^### Metrics/ { on = 1 } /^#### / { on = 0 } on' "$out/summary.md")
[ -n "$metrics" ] || die "$out/summary.md has no table of precision and detection"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then printf '\n## programs\n%s\n' "$metrics" >>"$GITHUB_STEP_SUMMARY"; fi
scripts/ci/bench-programs.sh "$out" "$benchcmp"
