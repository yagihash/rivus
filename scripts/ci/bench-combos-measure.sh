#!/usr/bin/env bash
# A step of the job bench. Usage: scripts/ci/bench-combos-measure.sh [output directory (default: bench-out/combos)]
# It measures the combos of rivus-bench (`BENCH_COMBOS=only make bench-flow`: benchcmp combos, with the flags of bench-flow, -numeric-taint and the calls) into
# the output directory (combo-rows.tsv, combo-calls.tsv, combos.json, summary.md) and checks their ratchet (scripts/ci/bench-combos.sh against
# scripts/bench/baselines/combos; in a pull request against the base's too). It is a job of its own so that the job bench-flow keeps its time: with the
# combos in it, bench-flow (go) took 6 min 38 s, 2 min 29 s of it the combos (CI of a6a74808). The two jobs run side by side; ci-ok waits for both.
# The numbers are the ones bench-flow.sh measured with the combos in it: the same benchcmp combos, the same flags, the same baseline. pages.yml builds the site
# from this job's artifact. Rust (rivus-bench v0.8.0) needs what the job bench-flow (rust) needs:
# the pinned nightly, the Rust extractor (RIVUS_RUST_EXTRACTOR) and RIVUS_UNSAFE_HOST_EXEC=1 (the fixtures are trusted code).
# BENCH_COMBOS_DIR (both, arg, ret, xmod, async, dyn, nest or try; default both) is the direction to measure: a job of bench-combos in ci.yml measures the directions of its group one after the other, each as a run of its own with BENCH_COMBOS_DIR (BENCH_COMBOS_DIRS, below; the return direction
# made bench-combos (go) 6 min 5 s, and the other module, xmod, is a third), and the ratchet checks only that direction.
# The tables of the combos (summary.md: the section of the combos, per language and context) are printed to the log too: CI keeps no file of this job.
# A measurement that classified no flow row of a language with a ground truth of the combos fails (bench-combos.sh fails too when a language is not reported).
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/combo-dirs.sh"
out=${1:-bench-out/combos}
# BENCH_COMBOS_DIRS (directions separated by spaces; the job of ci.yml sets it from the matrix, see bench_groups): measure each direction as a run of its own (BENCH_COMBOS_DIR, into
# <out>-<dir>, so the output and the ratchet of a direction are what a job of that direction alone gave), one after the other. One that fails does not stop the ones after it; the
# script fails when any failed.
if [ -n "${BENCH_COMBOS_DIRS:-}" ]; then
  status=0
  for d in $BENCH_COMBOS_DIRS; do
    combo_dir_ok "$d" && [ "$d" != both ] || die "BENCH_COMBOS_DIRS: $d is not a direction"
    BENCH_COMBOS_DIRS= BENCH_COMBOS_DIR=$d "$0" "$out-$d" || { status=1; echo "== bench-combos ($d) FAILED" >&2; }
  done
  exit "$status"
fi
rm -rf "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
export BENCH_COMBOS_DIR=${BENCH_COMBOS_DIR:-both}
work=$(mktemp -d "$TMP_DIR/bench-combos-measure.XXXXXX")
trap 'rm -rf "$work"' EXIT
BENCH_COMBOS=only make bench-flow BENCH_OUT="$out"
[ -s "$out/combos.json" ] || die "$out/combos.json is missing or empty"
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
cat "$out/summary.md" >&2
# every uncertain_miss row with the uncertainties that made it so (kind@place/role, see Result.pathHits), to the log (CI keeps no file of a pull request)
{ echo "== combo flow rows that are uncertain_miss, with their uncertainties"; awk -F'\t' '$12 == "uncertain_miss"' "$out/combo-rows.tsv" | cut -f1-6,8,9,13; } >&2
# every measured language with a ground truth has flow rows (the first column of combo-rows.tsv is the language; a language with no ground truth, Rust
# before rivus-bench v0.8.0, is named in no_truth of combos.json and has none; the return direction of v0.11.0 and the other module of v0.18.0 are counted per language the same way, "<lang>:ret", "<lang>:xmod" and, of v0.19.0, "<lang>:async")
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  if jq -e --arg l "$l" '(.no_truth // []) | index($l)' "$out/combos.json" >/dev/null; then
    log "combos ($l): no ground truth in this rivus-bench"
    continue
  fi
  # a direction that the job measures: a language with no ground truth in it is named in no_truth as "<lang>:<dir>" (the second column of combo-rows.tsv is dir)
  for d in $(combo_dirs_all); do
    [ "$BENCH_COMBOS_DIR" = both ] || [ "$BENCH_COMBOS_DIR" = "$d" ] || continue
    key=$l
    [ "$d" = arg ] || key=$l:$d
    if [ "$d" != arg ] && jq -e --arg l "$key" '(.no_truth // []) | index($l)' "$out/combos.json" >/dev/null; then
      log "combos ($l, $d): no ground truth in this rivus-bench"
      continue
    fi
    need_nonzero "combo rows classified ($l, $d)" "$(awk -F'\t' -v l="$l" -v d="$d" 'NR > 1 && $1 == l && $2 == d { n++ } END { print n + 0 }' "$out/combo-rows.tsv")"
  done
done
# benchcmp is built first and then run (see bench-flow.sh: the messages of the go command must not mix into summary.md)
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
scripts/ci/bench-combos.sh "$out" "$benchcmp"
