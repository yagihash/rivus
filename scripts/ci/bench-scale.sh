#!/usr/bin/env bash
# The scale watch of one language, in the job bench-flow of that language. Usage: scripts/ci/bench-scale.sh <language: go|dart|rust> <output directory>
# It runs scripts/ci/scale-watch.sh on the shapes of the language (go: shapes.json, dart: shapes-dart.json, rust: shapes-rust.json), so that pages.yml does not
# have to measure (it has no Rust extractor and no cargo). ci.yml uploads the output directory as the artifact bench-scale-<language> on a push to main;
# scripts/ci/pages-merge.sh puts the artifacts of the languages together and pages-build.sh reads them.
# go and dart also compare the counts of the heavy shapes with scripts/scalecmp/baseline-heavy{,-dart}.json.
# A gate that fails does not fail this script when the report of it is written (scale.json with "ok": false): CI must succeed for pages.yml to publish, and the page and
# the history show the failed gate, after which pages.yml fails its job `gate` (as before). Anything else that fails (it could not measure) fails this script.
source "$(dirname "$0")/lib.sh"
lang=${1:?usage: bench-scale.sh <go|dart|rust> <output directory>}
out=${2:?usage: bench-scale.sh <go|dart|rust> <output directory>}
case "$lang" in
  go) config=scripts/scalecmp/shapes.json heavy=scripts/scalecmp/shapes-heavy.json baseline=scripts/scalecmp/baseline-heavy.json ;;
  dart) config=scripts/scalecmp/shapes-dart.json heavy=scripts/scalecmp/shapes-heavy-dart.json baseline=scripts/scalecmp/baseline-heavy-dart.json ;;
  rust) config=scripts/scalecmp/shapes-rust.json heavy= baseline= ;; # rivus-bench has no heavy shape for Rust
  *) die "unknown language: $lang" ;;
esac
status=0
SCALE_WATCH_FORCE=1 SCALE_CONFIG=${SCALE_CONFIG:-$config} \
  SCALE_HEAVY_CONFIG=${SCALE_HEAVY_CONFIG-$heavy} SCALE_HEAVY_BASELINE=${SCALE_HEAVY_BASELINE-$baseline} scripts/ci/scale-watch.sh "$out" || status=$?
[ -s "$out/scale.json" ] || die "the scale watch of $lang left no scale.json (exit $status)"
if [ "$status" -ne 0 ]; then
  [ "$(jq '.ok == false and (.shapes | length) > 0' "$out/scale.json")" = true ] || die "the scale watch of $lang failed and left no report of a failed gate"
  # CI stays green (see above), so each failure is also an annotation of the run: which shape, size and count
  jq -r '.failures[] | "::error title=Scale watch::" + .' "$out/scale.json"
  log "bench-scale: the gate of the scale of $lang failed; the report is kept, and pages.yml fails after it publishes"
fi
