#!/usr/bin/env bash
# The heavy measurement of .github/workflows/measure.yml: one shape, one language, the sizes from small to large in this one process, up to a limit of the
# memory or of the time. Usage: scripts/ci/measure.sh <go|dart> <shape> <sizes> <timeout> <memory> <output directory>
#   sizes: small to large, comma separated: a number is the value of the shape's knob, xK is K times the base of the shape (x1,x2,x4,x8)
#   timeout: -timeout of rivus for each size (Go duration: 10m, 90s, 1h30m)   memory: -stop-memory of rivus for each size (12GiB, 512MiB, 8GB)
# It runs scripts/scalecmp in its ladder mode (scripts/scalecmp/ladder.go), which writes measure.json (one result: the work of each size, the time, the peak of
# the memory, where it stopped and why, how the counts grow) and measure.md into the output directory (both again after every size; the log has a line
# before each size and its row after it, which is all that is left when the runner dies), and appends measure.md to the job's summary
# ($GITHUB_STEP_SUMMARY). A limit that is reached is a result and the script succeeds; a size that fails (not a limit) fails it, after the files are written.
# The values come from the inputs of a workflow_dispatch, so they are checked here before any of them reaches a command line.
# The shape is looked up in every configuration of the language in SCALE_DIR (default scripts/scalecmp): shapes*.json for go (shapes.json, shapes-heavy.json, ...),
# shapes*-dart.json for dart (shapes-dart.json, shapes-heavy-dart.json, ...). The name must be in exactly one of them. SCALE_DIR is for a test.
source "$(dirname "$0")/lib.sh"
[ $# -eq 6 ] || die "usage: measure.sh <go|dart> <shape> <sizes> <timeout> <memory> <output directory>"
lang=$1 shape=$2 sizes=$3 limit_time=$4 limit_mem=$5 out=$6
scale_dir=${SCALE_DIR:-scripts/scalecmp}
candidates=()
case "$lang" in
  go) for f in "$scale_dir"/shapes*.json; do case "$f" in *-dart.json | *-rust.json) ;; *) candidates+=("$f") ;; esac; done ;;
  dart) candidates=("$scale_dir"/shapes*-dart.json) ;;
  *) die "lang must be go or dart, not '$lang'" ;;
esac
[[ $shape =~ ^[a-z0-9][a-z0-9-]*$ ]] || die "shape '$shape' is not a shape name (lower case, digits, -)"
[[ $sizes =~ ^x?[0-9]{1,8}(,x?[0-9]{1,8})*$ ]] || die "sizes '$sizes' must be numbers or xK, comma separated (1,2,4 or x1,x2,x4)"
[[ $limit_time =~ ^([0-9]+[hms])+$ ]] || die "timeout '$limit_time' must be a duration such as 10m, 90s or 1h30m"
[[ $limit_mem =~ ^[0-9]+(GiB|MiB|GB|MB)$ ]] || die "memory '$limit_mem' must be a size such as 12GiB or 512MiB"
command -v jq >/dev/null || die "jq is needed"
config=
for f in "${candidates[@]}"; do
  [ -f "$f" ] || continue
  if jq -e --arg n "$shape" 'any(.shapes[]; .name == $n)' "$f" >/dev/null 2>&1; then
    [ -z "$config" ] || die "shape '$shape' is in both $config and $f: a shape name must be in one configuration only"
    config=$f
  fi
done
[ -n "$config" ] || die "no shape '$shape' in the $lang configurations of $scale_dir (${candidates[*]})"

rm -rf "$out"
mkdir -p "$out"
work=$(mktemp -d "$TMP_DIR/measure.XXXXXX")
# whatever happens, what was written so far goes to the summary (a cancelled job runs this too)
finish() {
  [ -s "$out/measure.md" ] && [ -n "${GITHUB_STEP_SUMMARY:-}" ] && cat "$out/measure.md" >>"$GITHUB_STEP_SUMMARY"
  rm -rf "$work"
}
trap finish EXIT
go build -o "$work/rivus" ./cmd/rivus
if [ "$lang" = dart ] && [ -z "${RIVUS_DART_EXTRACTOR:-}" ]; then
  command -v dart >/dev/null || die "dart is not installed (and RIVUS_DART_EXTRACTOR is not set)"
  RIVUS_DART_EXTRACTOR=$("$ROOT/scripts/bench/dart-extractor.sh")
  export RIVUS_DART_EXTRACTOR
fi
status=0
go run ./scripts/scalecmp -rivus "$work/rivus" -config "$config" -only "$shape" -sizes "$sizes" -timeout "$limit_time" -stop-memory "$limit_mem" \
  -json "$out/measure.json" -md "$out/measure.md" || status=$?
[ ! -s "$out/measure.md" ] || cat "$out/measure.md" >&2
[ -s "$out/measure.json" ] || die "the ladder left no measure.json (exit $status)"
[ "$(jq '.stages | length' "$out/measure.json")" -gt 0 ] || die "the ladder ran no size"
[ "$status" -eq 0 ] || die "the ladder failed at a size that is not a limit (exit $status); see the table above"
log "measure: $(jq -r 'if .stopped_at then "stopped at \(.param)=\(.stopped_at) (\(.stop_kind))" else "every size ran" end' "$out/measure.json")"
