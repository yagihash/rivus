#!/usr/bin/env bash
# The watch on the scale of the analysis. Usage: scripts/ci/scale-watch.sh <output directory>
# Runs scripts/scalecmp (rivus on the inputs of goscalegen at N, 2N, 4N for each shape of scripts/scalecmp/shapes.json) and writes scale.json (one
# measurement, with the seconds it took) and scale.md into the output directory. It runs only on a push ($GITHUB_EVENT_NAME is push; $SCALE_WATCH_FORCE=1
# runs it anywhere, for a test or by hand); anything else logs that it did not run and exits 0 with no file. It is called by scripts/ci/pages-build.sh,
# which the workflow pages.yml (a push to main) runs, never by a pull request.
# The ratio of a doubling of the counts of work is gated: a gate that fails fails this script (exit 1) after the files are written. A watch that measured
# no shape fails too. SCALE_CONFIG is the file of the shapes (default scripts/scalecmp/shapes.json).
source "$(dirname "$0")/lib.sh"
out=${1:?usage: scale-watch.sh <output directory>}
if [ "${SCALE_WATCH_FORCE:-}" != 1 ] && [ "${GITHUB_EVENT_NAME:-}" != push ]; then
  log "scale-watch: not run (GITHUB_EVENT_NAME='${GITHUB_EVENT_NAME:-}', it runs on a push only)"
  exit 0
fi
command -v jq >/dev/null || die "jq is needed"
config=${SCALE_CONFIG:-scripts/scalecmp/shapes.json}
rm -rf "$out"
mkdir -p "$out"
work=$(mktemp -d "$TMP_DIR/scale-watch.XXXXXX")
trap 'rm -rf "$work"' EXIT
start=$SECONDS
go build -o "$work/rivus" ./cmd/rivus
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
log "scale-watch: $elapsed seconds (build, goscalegen and every run)"
[ "$status" -eq 0 ] || die "the gate of scale failed (see the table above)"
