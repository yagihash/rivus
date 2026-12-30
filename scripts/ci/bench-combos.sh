#!/usr/bin/env bash
# The ratchet of the combos. Usage: scripts/ci/bench-combos.sh [output directory (default: bench-out)] [benchcmp (default: built here)]
# bench-flow.sh (with the combos in it: pages.yml) calls it after its own ratchet, and bench-combos-measure.sh (the job bench-combos of ci.yml) after
# `BENCH_COMBOS=only make bench-flow`, with the same output directory: scripts/bench/flow.sh has already measured the combos (benchcmp combos) into
# <dir>/combos.json, so nothing is measured again here.
# The counts per language and context of combos.json are checked against scripts/bench/baselines/combos (`benchcmp combos-ratchet -langs $BENCH_LANGS`):
# the flow rows of a context as the rows of baselines/flow (a worse silent_miss, false_positive or match fails, a better one fails until the baseline is
# updated, a match_caveat that differs fails), the calls rows of a context as baselines/calls, and extra once per language. A language with no ground
# truth of the combos in this rivus-bench (Rust before v0.8.0) is said, not failed. A pass must name every language of BENCH_LANGS. When the check fails,
# the measured counts are printed as the baseline would hold them (the numbers to commit come from the log of CI).
# In a pull request ($BASE_SHA is set) the baseline must not be worse than the one of the base (`benchcmp combos-ratchet -base`; skipped while the base
# has no such file; a warning, not a failure, in the cases of scripts/ci/bench-base-mode.sh). The output goes to the end of <dir>/summary.md and the log.
# BENCH_FLOW_FLAGS=default (scripts/ci/bench-flow-default.sh) checks a combos.json of the default flags (the flow rows of type string, without -numeric-taint and
# without the calls) against the side flow_default of the same baseline (`benchcmp combos-ratchet -default-flags`); a language with no row of type string in
# this rivus-bench (a Rust one from before the string rows) is said, not failed.
# BENCH_COMBOS_BASELINE names the baseline (for the test). BENCH_COMBOS_DIR (both, arg, ret, xmod, async, dyn, nest or try; default both) is the direction the job measured (the jobs of
# bench-combos in ci.yml measure one each): only that direction is checked, `benchcmp combos-ratchet -dir`, and a pass must name every language in it.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
benchcmp=${2:-}
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
dir=${BENCH_COMBOS_DIR:-both}
source "$(dirname "$0")/combo-dirs.sh"
combo_dir_ok "$dir" || die "BENCH_COMBOS_DIR must be both or one of: $(combo_dirs_all | tr '\n' ' ')"
baseline=${BENCH_COMBOS_BASELINE:-scripts/bench/baselines/combos}
case "${BENCH_FLOW_FLAGS:-numeric}" in
  numeric) def_arg=(); title="Ratchet (baselines/combos)" ;;
  default) def_arg=(-default-flags); title="Ratchet (baselines/combos, default flags)" ;;
  *) die "BENCH_FLOW_FLAGS must be numeric or default" ;;
esac
[ -s "$out/combos.json" ] || die "$out/combos.json is missing or empty (make bench-flow writes it)"
work=$(mktemp -d "$TMP_DIR/bench-combos.XXXXXX")
trap 'rm -rf "$work"' EXIT
if [ -z "$benchcmp" ]; then
  # built first and then run, not `go run`: the messages of the go command must not mix into summary.md
  benchcmp=$work/benchcmp
  go build -o "$benchcmp" ./scripts/benchcmp
fi
ratchet_status=0
ratchet_out=$("$benchcmp" combos-ratchet ${def_arg[@]+"${def_arg[@]}"} -counts "$out/combos.json" -baseline "$baseline" -langs "$BENCH_LANGS" -dir "$dir" 2>&1) || ratchet_status=$?
# a pass says every language it compared (or that it has no ground truth): a pass that compared nothing is not a pass
if [ "$ratchet_status" -eq 0 ]; then
  IFS=, read -ra langs <<<"$BENCH_LANGS"
  # every direction of a language ("<lang>:ret" is the return direction, v0.11.0, "<lang>:xmod" the other module, v0.18.0, "<lang>:async" the async contexts, v0.19.0; one that has no ground truth says so)
  names=()
  for d in $(combo_dirs_all); do
    [ "$dir" = both ] || [ "$dir" = "$d" ] || continue
    if [ "$d" = arg ]; then names+=("${langs[@]}"); else names+=("${langs[@]/%/:$d}"); fi
  done
  for l in "${names[@]}"; do
    case "$ratchet_out" in *"$l: "[1-9]*" contexts"* | *"$l: no ground truth"* | *"$l: no row of type string"*) ;; *) ratchet_status=1; ratchet_out="$ratchet_out
benchcmp combos-ratchet: FAIL (it did not report any context of $l)" ;; esac
  done
fi
if [ "$ratchet_status" -ne 0 ] && "$benchcmp" combos-ratchet ${def_arg[@]+"${def_arg[@]}"} -counts "$out/combos.json" -baseline "$work/measured.json" -update >/dev/null 2>&1; then
  ratchet_out="$ratchet_out
the measured counts, as benchcmp combos-ratchet -update writes them for the languages measured here:
$(cat "$work/measured.json")"
fi
bench_ratchet_base "benchcmp combos-ratchet -base" "$baseline" "" "$benchcmp" "$work" skip combos-ratchet
printf '\n## %s\n\n```\n%s\n%s\n```\n' "$title" "$ratchet_out" "$base_out" >>"$out/summary.md"
printf '%s\n%s\n' "$ratchet_out" "$base_out" >&2
[ "$ratchet_status" -eq 0 ] || bench_note_failure "ratchet of baselines/combos ($dir${def_arg[0]:+, default flags})" "$ratchet_out"
[ "$base_status" -eq 0 ] || bench_note_failure "baselines/combos against the base" "$base_out"
[ "$ratchet_status" -eq 0 ] || die "the ratchet of the combos failed (see $out/summary.md)"
[ "$base_status" -eq 0 ] || die "the check of baselines/combos against the base failed (see $out/summary.md)"
