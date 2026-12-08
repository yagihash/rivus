#!/usr/bin/env bash
# Checks scripts/ci/scale-watch.sh on Rust shapes: they are measured (rivus-bench gen-scale), every run has the time of rivus index and of rivus graph, and two
# runs have the same counts of work. It needs the Rust extractor ($RIVUS_RUST_EXTRACTOR or rivus-rust on PATH), the pinned nightly's cargo, $RIVUS_UNSAFE_HOST_EXEC=1
# and rivus-bench (scripts/bench/fetch.sh, or RIVUS_BENCH=<a checkout>). It is not a *_test.sh of scripts/ci/script-tests.sh, because the job of that script has no
# Rust extractor: run it by hand (the job `bench-flow` runs the same watch for each language on every push to main). Usage: scripts/ci/scale-watch-rust-check.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/scale-watch-rust.XXXXXX")
trap 'rm -rf "$t"' EXIT
unset SCALE_WATCH_FORCE SCALE_CONFIG
export GITHUB_EVENT_NAME=push
w() { jq -c '[.shapes[] | {name, runs: [.runs[] | {n, work}]}]' "$1"; }
cat > "$t/rust.json" <<'J'
{"defaults": {"gen": "rivus-bench", "lang": "rust", "param": "n", "steps": 3, "gate": ["reanalyses", "adds_total", "summary_elems", "summary_steps"], "max_ratio": 2.5},
 "shapes": [{"name": "rust-closure", "gen_shapes": "closure", "base": 20}, {"name": "rust-callsites", "gen_shapes": "callsites", "base": 20}]}
J
SCALE_CONFIG="$t/rust.json" scripts/ci/scale-watch.sh "$t/f" >/dev/null 2>&1 || die "a Rust config failed"
SCALE_CONFIG="$t/rust.json" scripts/ci/scale-watch.sh "$t/g" >/dev/null 2>&1 || die "a Rust config failed the second time"
[ "$(jq '[.shapes[] | select(.lang == "rust")] | length' "$t/f/scale.json")" = 2 ] || die "not two Rust shapes in scale.json"
jq -e '[.shapes[].runs[] | select(.index_ms > 0 and .graph_callers_ms > 0 and .graph_path_ms > 0)] | length == 6' "$t/f/scale.json" >/dev/null || die "not the time of index and graph in every Rust run"
[ "$(w "$t/f/scale.json")" = "$(w "$t/g/scale.json")" ] || die "the counts of work of Rust differ between two runs"
grep -q 'rivus index' "$t/f/scale.md" || die "no table of the time of index in scale.md"
echo "scale-watch-rust-check: ok" >&2
