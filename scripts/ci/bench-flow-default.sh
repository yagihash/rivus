#!/usr/bin/env bash
# The measurement of the jobs bench-flow-default and bench-small (each runs the parts it is given by BENCH_DEFAULT_PART). Usage: scripts/ci/bench-flow-default.sh [output directory (default: bench-out/default)]
# It measures the flow of values with the default flags (`BENCH_FLOW_FLAGS=default make bench-flow`: without -numeric-taint, and only the rows of type string; the
# int rows are out of scope, see `go doc ./scripts/benchcmp`) and writes rows.tsv and summary.md into the output directory. It is a job of its own so that
# scripts/ci/bench-flow.sh keeps its time (ci.yml keeps its output as an artifact on a push to main, and pages.yml builds the site from it).
# The numbers are a ratchet (scripts/bench/baselines/flow-default, `benchcmp ratchet`), checked as the one of bench-flow.sh is: a worse or a better count fails, and so does a match_caveat that
# differs from the baseline, either way (it has no worse side); in a
# pull request ($BASE_SHA is set) the baseline must not be worse than the base's (skipped when the base has no such file), a warning only for a change of the
# definition of the bench (scripts/ci/bench-base-mode.sh). A measurement that classified no row, or none of a language, fails too.
# The combos of rivus-bench are measured here with the default flags too (their rows of type string; Go from rivus-bench v0.9.0), and checked against the side
# flow_default of scripts/bench/baselines/combos (scripts/ci/bench-combos.sh with BENCH_FLOW_FLAGS=default). The tables of the combos are printed to the log.
# BENCH_DEFAULT_PART (default both) splits the work so that CI runs it in several jobs per language (BENCH_DEFAULT_PARTS of the matrix of bench-flow-default in ci.yml, from default_groups of combo-dirs.sh): rows measures the rows
# and checks the ratchet of baselines/flow-default (rows.tsv, summary.md); a direction of the combos (arg, ret, xmod, async, dyn, nest or try, as in the job bench-combos) measures
# that direction and checks it against the side flow_default of baselines/combos (combos.json, combo-rows.tsv, summary.md). Each part does what both did on its share (the
# same make bench-flow with BENCH_COMBOS=without or only and BENCH_COMBOS_DIR, the same ratchets); pages-merge.sh puts them together.
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/combo-dirs.sh"
# BENCH_DEFAULT_PARTS (directions separated by spaces; the job bench-flow-default of ci.yml sets it from the matrix, see default_groups): measure each as a run of its own
# (BENCH_DEFAULT_PART, into <out>-<dir>, so the output and the ratchet of a direction are what a job of that direction alone gave), one after the other. One that fails does not stop
# the ones after it; the script fails when any failed.
if [ -n "${BENCH_DEFAULT_PARTS:-}" ]; then
  out=${1:-bench-out/default}
  status=0
  for d in $BENCH_DEFAULT_PARTS; do
    combo_dir_ok "$d" && [ "$d" != both ] || die "BENCH_DEFAULT_PARTS: $d is not a direction"
    BENCH_DEFAULT_PARTS= BENCH_DEFAULT_PART=$d "$0" "$out-$d" || { status=1; echo "== bench-flow-default ($d) FAILED" >&2; }
  done
  exit "$status"
fi
part=${BENCH_DEFAULT_PART:-both}
case "$part" in
  both) bench_combos=with ;;
  rows) bench_combos=without ;;
  *) combo_dir_ok "$part" && [ "$part" != both ] || die "BENCH_DEFAULT_PART must be both, rows or one of: $(combo_dirs_all | tr '\n' ' ')"
     bench_combos=only; export BENCH_COMBOS_DIR=$part ;;
esac
out=${1:-bench-out/default}
rm -rf "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
work=$(mktemp -d "$TMP_DIR/bench-flow-default.XXXXXX")
trap 'rm -rf "$work"' EXIT
BENCH_COMBOS=$bench_combos BENCH_FLOW_FLAGS=default make bench-flow BENCH_OUT="$out"
IFS=, read -ra langs <<<"$BENCH_LANGS"
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
# benchcmp is built first and then run (see bench-flow.sh: the messages of the go command must not mix into summary.md)
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
status=0
if [ "$part" = both ] || [ "$part" = rows ]; then
  need_nonzero "rows classified (default flags)" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$out/rows.tsv")"
  for l in "${langs[@]}"; do
    need_nonzero "rows classified (default flags, $l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
  done
  ratchet_status=0
  ratchet_out=$("$benchcmp" ratchet -rows "$out/rows.tsv" -baseline scripts/bench/baselines/flow-default -langs "$BENCH_LANGS" 2>&1) || ratchet_status=$?
  printf '%s\n' "$ratchet_out" | tee -a "$out/summary.md" >&2
  bench_ratchet_base "benchcmp ratchet -base (default flags)" scripts/bench/baselines/flow-default "$out/rows.tsv" "$benchcmp" "$work" skip
  printf '%s\n' "$base_out" | tee -a "$out/summary.md" >&2
  [ "$ratchet_status" -eq 0 ] || bench_note_failure "ratchet of baselines/flow-default" "$ratchet_out"
  [ "$base_status" -eq 0 ] || bench_note_failure "baselines/flow-default against the base" "$base_out"
  status=$ratchet_status
  [ "$status" -ne 0 ] || status=$base_status
fi
if [ "$part" != rows ]; then
  [ -s "$out/combos.json" ] || die "$out/combos.json is missing or empty"
  # the section of the combos (per language and context) goes to the log: CI keeps no file of this job
  sed -n '/^## Combos/,$p' "$out/summary.md" >&2
  # the combos: make bench-flow measured their rows of type string into combos.json (benchcmp combos -default-flags -calls=false); their ratchet is the
  # side flow_default of scripts/bench/baselines/combos (scripts/ci/bench-combos.sh, which appends to summary.md)
  combos_status=0
  BENCH_FLOW_FLAGS=default scripts/ci/bench-combos.sh "$out" "$benchcmp" || combos_status=$?
  [ "$status" -ne 0 ] || status=$combos_status
fi
exit "$status"
