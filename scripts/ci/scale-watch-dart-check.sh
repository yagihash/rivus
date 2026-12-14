#!/usr/bin/env bash
# Checks scripts/ci/scale-watch.sh on Dart shapes: they are measured (rivus-bench gen-scale), every run has the time of rivus index and of rivus graph, and two
# runs have the same counts of work. It needs the Dart SDK, the Dart extractor ($RIVUS_DART_EXTRACTOR, or else the one scripts/bench/dart-extractor.sh picks; a rivus-dart on PATH is never used) and rivus-bench (scripts/bench/fetch.sh,
# or RIVUS_BENCH=<a checkout>). It is not a *_test.sh of scripts/ci/script-tests.sh, because the job of that script has no Dart SDK: run it by hand
# (the job `pages` runs the same watch on every push to main). Usage: scripts/ci/scale-watch-dart-check.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/scale-watch-dart.XXXXXX")
trap 'rm -rf "$t"' EXIT
unset SCALE_WATCH_FORCE SCALE_CONFIG
export GITHUB_EVENT_NAME=push
w() { jq -c '[.shapes[] | {name, runs: [.runs[] | {n, work}]}]' "$1"; }
# Dart shapes (rivus-bench gen-scale; the extractor is compiled when none is named): measured, with the time of rivus index and of graph, and the same work twice
cat > "$t/dart.json" <<'J'
{"defaults": {"gen": "rivus-bench", "lang": "dart", "param": "n", "steps": 3, "gate": ["reanalyses", "adds_total", "summary_elems", "summary_steps"], "max_ratio": 2.5},
 "shapes": [{"name": "dart-closure", "gen_shapes": "closure", "base": 20}, {"name": "dart-callsites", "gen_shapes": "callsites", "base": 20}]}
J
SCALE_CONFIG="$t/dart.json" scripts/ci/scale-watch.sh "$t/f" >/dev/null 2>&1 || die "a Dart config failed"
SCALE_CONFIG="$t/dart.json" scripts/ci/scale-watch.sh "$t/g" >/dev/null 2>&1 || die "a Dart config failed the second time"
[ "$(jq '[.shapes[] | select(.lang == "dart")] | length' "$t/f/scale.json")" = 2 ] || die "not two Dart shapes in scale.json"
jq -e '[.shapes[].runs[] | select(.index_ms > 0 and .graph_callers_ms > 0 and .graph_path_ms > 0)] | length == 6' "$t/f/scale.json" >/dev/null || die "not the time of index and graph in every Dart run"
[ "$(w "$t/f/scale.json")" = "$(w "$t/g/scale.json")" ] || die "the counts of work of Dart differ between two runs"
grep -q 'rivus index' "$t/f/scale.md" || die "no table of the time of index in scale.md"
echo "scale-watch-dart-check: ok" >&2
