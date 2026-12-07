#!/usr/bin/env bash
# Checks scripts/ci/scale-watch.sh: it does not run outside a push (and says so), it measures and writes scale.json when it runs, two runs have the same counts of
# work, and the gate fails (exit 1, with the files written) on a shape that grows by the square. Usage: scripts/ci/scale-watch_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/scale-watch-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
unset SCALE_WATCH_FORCE SCALE_CONFIG
# not a push: nothing runs, and the log says so
out=$(GITHUB_EVENT_NAME=pull_request scripts/ci/scale-watch.sh "$t/pr" 2>&1) || die "a pull request failed"
case "$out" in *"not run"*) ;; *) die "no line that it did not run: $out" ;; esac
[ ! -e "$t/pr/scale.json" ] || die "a pull request wrote scale.json"
out=$(env -u GITHUB_EVENT_NAME scripts/ci/scale-watch.sh "$t/none" 2>&1) || die "no event failed"
[ ! -e "$t/none/scale.json" ] || die "no event wrote scale.json"
# a small config: a linear shape and one that grows by the square (goscalegen quadratic)
cat > "$t/ok.json" <<'J'
{"defaults": {"steps": 3, "fixed": {"funcs": 10, "pkgs": 2}, "gate": ["reanalyses", "adds_total", "summary_elems", "summary_steps"], "max_ratio": 2.5},
 "shapes": [{"name": "callchain", "gen_shapes": "callchain", "param": "calls", "base": 20, "limits": {"summary_steps": 4.3}}, {"name": "closures", "gen_shapes": "closures", "param": "closures", "base": 10}]}
J
sed 's/"shapes": \[/"shapes": [{"name": "quadratic", "gen_shapes": "quadratic", "param": "quad", "base": 20},/' "$t/ok.json" > "$t/bad.json"
export GITHUB_EVENT_NAME=push
SCALE_CONFIG="$t/ok.json" scripts/ci/scale-watch.sh "$t/a" >/dev/null 2>&1 || die "a linear config failed"
SCALE_CONFIG="$t/ok.json" scripts/ci/scale-watch.sh "$t/b" >/dev/null 2>&1 || die "a linear config failed the second time"
[ "$(jq '.shapes | length' "$t/a/scale.json")" = 2 ] || die "not two shapes in scale.json"
[ "$(jq '.ok' "$t/a/scale.json")" = true ] || die "ok is not true"
jq -e '.elapsed_seconds >= 0' "$t/a/scale.json" >/dev/null || die "no elapsed_seconds"
[ -s "$t/a/scale.md" ] || die "no scale.md"
# the same counts of work in two runs (the times and the memory are not compared)
w() { jq -c '[.shapes[] | {name, runs: [.runs[] | {n, work}]}]' "$1"; }
[ "$(w "$t/a/scale.json")" = "$(w "$t/b/scale.json")" ] || die "the counts of work differ between two runs"
# the gate fires on a shape that grows by the square, and the report is still written
status=0
SCALE_CONFIG="$t/bad.json" scripts/ci/scale-watch.sh "$t/c" >"$t/c.log" 2>&1 || status=$?
[ "$status" -eq 1 ] || die "a quadratic shape: exit $status, want 1"
[ "$(jq '.ok' "$t/c/scale.json")" = false ] || die "a quadratic shape: ok is not false"
jq -e '.failures | map(select(contains("quadratic"))) | length > 0' "$t/c/scale.json" >/dev/null || die "the failure does not name the shape"
# the new counts alone, with a limit of the shape: the quadratic shape fails on summary_elems or summary_steps, not only on the old counts
cat > "$t/new.json" <<'J'
{"defaults": {"steps": 3, "fixed": {"funcs": 10, "pkgs": 2}, "gate": ["summary_elems", "summary_steps"], "max_ratio": 2.5},
 "shapes": [{"name": "quadratic", "gen_shapes": "quadratic", "param": "quad", "base": 20, "limits": {"summary_elems": 2.3, "summary_steps": 2.3}}]}
J
status=0
SCALE_CONFIG="$t/new.json" scripts/ci/scale-watch.sh "$t/e" >"$t/e.log" 2>&1 || status=$?
[ "$status" -eq 1 ] || die "a quadratic shape on the new counts: exit $status, want 1"
jq -e '.failures | map(select(contains("quadratic") and (contains("summary_elems") or contains("summary_steps")))) | length > 0' "$t/e/scale.json" >/dev/null || die "the failure is not on summary_elems or summary_steps: $(jq -c .failures "$t/e/scale.json")"
# a config with no shape measures nothing: it fails
echo '{"defaults": {}, "shapes": []}' > "$t/empty.json"
! SCALE_CONFIG="$t/empty.json" scripts/ci/scale-watch.sh "$t/d" >/dev/null 2>&1 || die "a config with no shape passed"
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
echo "scale-watch_test: ok" >&2
