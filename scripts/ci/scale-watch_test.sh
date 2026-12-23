#!/usr/bin/env bash
# Checks scripts/ci/scale-watch.sh: it does not run outside a push (and says so), it measures and writes scale.json when it runs, a pull request (through
# bench-scale.sh) compares the heavy shapes alone, two runs have the same counts of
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
# the heavy shapes are compared with a baseline: a count above it fails the gate of the report, and its shapes are not rows of the report
cat > "$t/heavy.json" <<'J'
{"defaults": {"steps": 3, "fixed": {"funcs": 10, "pkgs": 2}}, "shapes": [{"name": "heavy-closures", "gen_shapes": "closures", "param": "closures", "base": 10}]}
J
go build -o "$t/rivus" ./cmd/rivus
go run ./scripts/scalecmp -rivus "$t/rivus" -config "$t/heavy.json" -steps 2 -baseline "$t/base.json" -write-baseline >/dev/null 2>&1 || die "the baseline was not written"
export SCALE_HEAVY_CONFIG="$t/heavy.json" SCALE_HEAVY_BASELINE="$t/base.json"
SCALE_CONFIG="$t/ok.json" scripts/ci/scale-watch.sh "$t/f" >"$t/f.log" 2>&1 || die "heavy shapes at their baseline failed: $(cat "$t/f.log")"
[ "$(jq '.ok == true and (.shapes | length) == 2' "$t/f/scale.json")" = true ] || die "the report with heavy shapes: $(jq -c '{ok, failures}' "$t/f/scale.json")"
[ "$(jq '[.shapes[].runs[]] | length' "$t/f/scale-heavy.json")" = 2 ] || die "not two sizes of the heavy shape"
jq '.shapes["heavy-closures"]["20"].adds_total -= 1' "$t/base.json" > "$t/low.json"
status=0
SCALE_HEAVY_BASELINE="$t/low.json" SCALE_CONFIG="$t/ok.json" scripts/ci/scale-watch.sh "$t/g" >"$t/g.log" 2>&1 || status=$?
[ "$status" -eq 1 ] || die "a count above the baseline: exit $status, want 1"
jq -e '.ok == false and (.failures[0] | startswith("heavy-closures closures=20: adds_total "))' "$t/g/scale.json" >/dev/null || die "the failure: $(jq -c '{ok, failures}' "$t/g/scale.json")"
grep -q 'heavy-closures closures=20: adds_total' "$t/g/scale.md" || die "scale.md does not say what is above the baseline"
# in CI the failed gate is kept for Pages (bench-scale.sh succeeds), and each failure is an annotation
out=$(SCALE_HEAVY_BASELINE="$t/low.json" SCALE_CONFIG="$t/ok.json" scripts/ci/bench-scale.sh go "$t/k" 2>/dev/null) || die "bench-scale.sh failed on a failed gate"
grep -q '^::error title=Scale watch::heavy-closures closures=20: adds_total ' <<<"$out" || die "no annotation: $out"
# in a pull request only the heavy shapes are compared: at the baseline it passes, a count above it fails and says which count and how to rewrite the baseline
pr() { env -u GITHUB_STEP_SUMMARY GITHUB_EVENT_NAME=pull_request scripts/ci/bench-scale.sh "$@"; }
pr go "$t/l" >"$t/l.log" 2>&1 || die "a pull request at the baseline failed: $(cat "$t/l.log")"
[ -s "$t/l/scale-heavy.json" ] && [ ! -e "$t/l/scale.json" ] || die "a pull request did not measure the heavy shapes alone"
status=0
SCALE_HEAVY_BASELINE="$t/low.json" pr go "$t/m" >"$t/m.log" 2>&1 || status=$?
[ "$status" -ne 0 ] || die "a pull request above the baseline passed"
grep -q '^::error title=Heavy shapes::heavy-closures closures=20: adds_total .* → ' "$t/m.log" || die "no annotation: $(cat "$t/m.log")"
grep -qF -- "-config $t/heavy.json -steps 2 -baseline $t/low.json -write-baseline" "$t/m.log" || die "no command to rewrite the baseline: $(cat "$t/m.log")"
# a count below the baseline does not fail, and says how to rewrite it
jq '.shapes["heavy-closures"]["20"].adds_total += 1' "$t/base.json" > "$t/high.json"
SCALE_HEAVY_BASELINE="$t/high.json" pr go "$t/n" >"$t/n.log" 2>&1 || die "a pull request below the baseline failed: $(cat "$t/n.log")"
grep -q 'adds_total .* is below the baseline' "$t/n.log" && grep -qF -- '-write-baseline' "$t/n.log" || die "no note below the baseline: $(cat "$t/n.log")"
(unset SCALE_HEAVY_CONFIG SCALE_HEAVY_BASELINE; pr rust "$t/o") >"$t/o.log" 2>&1 && [ ! -e "$t/o" ] || die "rust in a pull request has nothing to compare: $(cat "$t/o.log")"
unset SCALE_HEAVY_CONFIG SCALE_HEAVY_BASELINE
# a config with no shape measures nothing: it fails
echo '{"defaults": {}, "shapes": []}' > "$t/empty.json"
! SCALE_CONFIG="$t/empty.json" scripts/ci/scale-watch.sh "$t/d" >/dev/null 2>&1 || die "a config with no shape passed"
# a config with Rust shapes and no Rust extractor fails before it measures anything (the real run is scripts/ci/scale-watch-rust-check.sh and the job pages)
cat > "$t/rust.json" <<'J'
{"defaults": {"gen": "rivus-bench", "lang": "rust", "param": "n", "steps": 3, "gate": ["adds_total"], "max_ratio": 2.5}, "shapes": [{"name": "rust-closure", "gen_shapes": "closure", "base": 20}]}
J
status=0
out=$(PATH=/usr/bin:/bin RIVUS_RUST_EXTRACTOR=$t/none SCALE_CONFIG="$t/rust.json" scripts/ci/scale-watch.sh "$t/h" 2>&1) || status=$?
[ "$status" -ne 0 ] || die "a Rust config with no extractor passed"
case "$out" in *"no Rust extractor"*) ;; *) die "no line about the Rust extractor: $out" ;; esac
# a config with Dart shapes on a runner: a cached extractor of another source is not used (it is compiled again), through scripts/bench/dart-extractor.sh
mkdir -p "$t/fb" "$t/rt/rivus-bench-cache/dart"
cat > "$t/fb/dart" <<'FAKE'
#!/usr/bin/env bash
[ "$1" = pub ] && exit 0
out=; while [ $# -gt 0 ]; do [ "$1" = -o ] && out=$2; shift; done
echo compiled >> "$FAKE_LOG"; printf '#!/bin/sh\necho "rivus_dart rivus.ir/4 source=fakehash"\n' > "$out"; chmod +x "$out"
FAKE
cat > "$t/fb/go" <<'FAKE'
#!/usr/bin/env bash
case " $* " in
  " build "*) while [ $# -gt 0 ]; do [ "$1" = -o ] && : > "$2"; shift; done ;;
  *" ./scripts/scalecmp "*) echo "scalecmp $RIVUS_DART_EXTRACTOR" >> "$FAKE_LOG"
    while [ $# -gt 0 ]; do [ "$1" = -json ] && echo '{"ok":true,"shapes":[{"lang":"dart","runs":[{"index_ms":1}]}]}' > "$2"; shift; done ;;
  *) echo fakehash ;;
esac
FAKE
chmod +x "$t/fb/dart" "$t/fb/go"
printf '#!/bin/sh\necho "rivus_dart rivus.ir/4 source=oldhash"\n' > "$t/rt/rivus-bench-cache/dart/rivus-dart"; chmod +x "$t/rt/rivus-bench-cache/dart/rivus-dart"
cat > "$t/dart.json" <<'J'
{"defaults": {"gen": "rivus-bench", "lang": "dart"}, "shapes": [{"name": "dart-closure"}]}
J
: > "$t/flog"
env -u RIVUS_DART_EXTRACTOR -u BENCH_CACHE PATH="$t/fb:/usr/bin:/bin" RUNNER_TEMP="$t/rt" FAKE_LOG="$t/flog" SCALE_CONFIG="$t/dart.json" scripts/ci/scale-watch.sh "$t/i" >/dev/null 2>&1 || die "a Dart config with a stale cached extractor failed"
grep -qx compiled "$t/flog" || die "the cached extractor of another source was used without a compile"
grep -qx "scalecmp $t/rt/rivus-bench-cache/dart/rivus-dart" "$t/flog" || die "scalecmp did not get the compiled extractor: $(cat "$t/flog")"
[ "$("$t/rt/rivus-bench-cache/dart/rivus-dart" --version)" = "rivus_dart rivus.ir/4 source=fakehash" ] || die "the stale extractor is still there"
# a stale rivus-dart on PATH is not used either: the choice is dart-extractor.sh's alone
mkdir -p "$t/stale"
printf '#!/bin/sh\necho "rivus_dart rivus.ir/4 source=oldhash"\n' > "$t/stale/rivus-dart"; chmod +x "$t/stale/rivus-dart"
rm -rf "$t/rt/rivus-bench-cache"; : > "$t/flog"
env -u RIVUS_DART_EXTRACTOR -u BENCH_CACHE PATH="$t/stale:$t/fb:/usr/bin:/bin" RUNNER_TEMP="$t/rt" FAKE_LOG="$t/flog" SCALE_CONFIG="$t/dart.json" scripts/ci/scale-watch.sh "$t/j" >/dev/null 2>&1 || die "a Dart config with a stale rivus-dart on PATH failed"
grep -qx compiled "$t/flog" || die "the rivus-dart on PATH was used without a compile"
grep -qx "scalecmp $t/rt/rivus-bench-cache/dart/rivus-dart" "$t/flog" || die "scalecmp did not get the extractor of dart-extractor.sh: $(cat "$t/flog")"
grep -q 'shapes-rust.json' scripts/ci/scale-watch.sh || die "the default config does not have the Rust shapes"
echo "scale-watch_test: ok" >&2
