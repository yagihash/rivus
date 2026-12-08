#!/usr/bin/env bash
# The watch on the scale of the analysis. Usage: scripts/ci/scale-watch.sh <output directory>
# Runs scripts/scalecmp (rivus on the inputs of goscalegen at N, 2N, 4N for each shape of scripts/scalecmp/shapes.json, and on the Go-free inputs of the
# gen-scale of rivus-bench, the Dart shapes of scripts/scalecmp/shapes-dart.json and the Rust shapes of scripts/scalecmp/shapes-rust.json, where rivus index and rivus graph are timed too) and writes scale.json (one
# measurement, with the seconds it took) and scale.md into the output directory. It runs only on a push ($GITHUB_EVENT_NAME is push; $SCALE_WATCH_FORCE=1
# runs it anywhere, for a test or by hand); anything else logs that it did not run and exits 0 with no file. It is called by scripts/ci/bench-scale.sh, which the job
# bench-flow of ci.yml runs for each language on a push to main (pages.yml reads the report, it does not measure).
# The ratio of a doubling of the counts of work is gated: a gate that fails fails this script (exit 1) after the files are written. A watch that measured
# no shape fails too. SCALE_CONFIG is the file of the shapes (default: shapes.json, shapes-dart.json and shapes-rust.json, comma separated).
# A config with Dart shapes needs the Dart SDK and the Dart extractor: $RIVUS_DART_EXTRACTOR, or rivus-dart on PATH, or else it is compiled here (as bench/flow.sh does).
# A watch with Dart shapes that measured none (or no time of index and graph) fails too.
# A config with Rust shapes needs the Rust extractor ($RIVUS_RUST_EXTRACTOR, or rivus-rust on PATH: the job bench-flow (rust) builds it) and a cargo (Cargo.lock of each input is made
# with it), and $RIVUS_UNSAFE_HOST_EXEC=1 (the inputs are the trusted code of gen-scale; the job bench-flow sets it). It does not build the extractor. Same check on the result as Dart.
source "$(dirname "$0")/lib.sh"
out=${1:?usage: scale-watch.sh <output directory>}
if [ "${SCALE_WATCH_FORCE:-}" != 1 ] && [ "${GITHUB_EVENT_NAME:-}" != push ]; then
  log "scale-watch: not run (GITHUB_EVENT_NAME='${GITHUB_EVENT_NAME:-}', it runs on a push only)"
  exit 0
fi
command -v jq >/dev/null || die "jq is needed"
config=${SCALE_CONFIG:-scripts/scalecmp/shapes.json,scripts/scalecmp/shapes-dart.json,scripts/scalecmp/shapes-rust.json}
want_dart=0
want_rust=0
IFS=, read -ra config_files <<<"$config"
for f in "${config_files[@]}"; do
  [ -f "$f" ] || die "SCALE_CONFIG: $f is not a file"
  if grep -q '"lang": *"dart"' "$f"; then want_dart=1; fi
  if grep -q '"lang": *"rust"' "$f"; then want_rust=1; fi
done
if [ "$want_rust" -eq 1 ]; then
  [ -x "${RIVUS_RUST_EXTRACTOR:-}" ] || command -v rivus-rust >/dev/null 2>&1 || die "the config has Rust shapes and there is no Rust extractor (RIVUS_RUST_EXTRACTOR, or rivus-rust on PATH)"
  command -v cargo >/dev/null || die "the config has Rust shapes and there is no cargo"
fi
rm -rf "$out"
mkdir -p "$out"
work=$(mktemp -d "$TMP_DIR/scale-watch.XXXXXX")
trap 'rm -rf "$work"' EXIT
start=$SECONDS
go build -o "$work/rivus" ./cmd/rivus
if [ "$want_dart" -eq 1 ] && [ -z "${RIVUS_DART_EXTRACTOR:-}" ] && ! command -v rivus-dart >/dev/null 2>&1; then
  # on a runner, scripts/bench/flow.sh of the same job has compiled it already (the same source: one job is one commit)
  built=${BENCH_CACHE:-${RUNNER_TEMP:-}/rivus-bench-cache}/dart/rivus-dart
  if [ -n "${RUNNER_TEMP:-}" ] && [ -x "$built" ]; then
    export RIVUS_DART_EXTRACTOR=$built
  else
  command -v dart >/dev/null || die "the config has Dart shapes and there is no dart (and no extractor: RIVUS_DART_EXTRACTOR)"
  (cd extractor/dart && dart pub get --enforce-lockfile >&2 \
    && dart compile exe "-DRIVUS_SRC_HASH=$(cd "$ROOT" && go run ./scripts/extractor-hash dart)" bin/rivus_dart.dart -o "$work/rivus-dart" >&2)
  export RIVUS_DART_EXTRACTOR=$work/rivus-dart
  fi
fi
status=0
go run ./scripts/scalecmp -rivus "$work/rivus" -config "$config" -json "$work/scale.json" >"$out/scale.md" || status=$?
cat "$out/scale.md" >&2
# 0: every gate passed, 1: a gate failed (the report is written), 2: it could not measure
[ "$status" -le 1 ] || die "scalecmp could not measure (exit $status)"
[ -s "$work/scale.json" ] || die "scalecmp wrote no scale.json"
elapsed=$((SECONDS - start))
jq --argjson e "$elapsed" '. + {elapsed_seconds: $e}' "$work/scale.json" > "$out/scale.json"
need_nonzero "shapes measured" "$(jq '.shapes | length' "$out/scale.json")"
need_nonzero "runs measured" "$(jq '[.shapes[].runs | length] | add // 0' "$out/scale.json")"
if [ "$want_dart" -eq 1 ]; then
  need_nonzero "Dart shapes measured" "$(jq '[.shapes[] | select(.lang == "dart")] | length' "$out/scale.json")"
  need_nonzero "Dart runs with the time of rivus index" "$(jq '[.shapes[] | select(.lang == "dart") | .runs[] | select(.index_ms > 0)] | length' "$out/scale.json")"
fi
if [ "$want_rust" -eq 1 ]; then
  need_nonzero "Rust shapes measured" "$(jq '[.shapes[] | select(.lang == "rust")] | length' "$out/scale.json")"
  need_nonzero "Rust runs with the time of rivus index" "$(jq '[.shapes[] | select(.lang == "rust") | .runs[] | select(.index_ms > 0)] | length' "$out/scale.json")"
fi
log "scale-watch: $elapsed seconds (build, the generators, the extractor of Dart if it was compiled, and every run)"
[ "$status" -eq 0 ] || die "the gate of scale failed (see the table above)"
