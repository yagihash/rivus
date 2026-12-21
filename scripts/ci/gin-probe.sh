#!/usr/bin/env bash
# Temporary probe (investigation, never merged): the deps step of the dependency watch, run twice per program.
# Run A: the same flags as scripts/ci/bench-deps.sh. Run B: with -pass-stats and the full detail, to name the functions that a clock stopped and where the time went.
set -u
root=$PWD
out=$root/${1:-probe-out}
mkdir -p "$out"
make build >&2
for name in gin validator; do
  dir=testdata/go-deps/$name
  (cd "$dir" && go mod download) || exit 1
  for run in A B; do
    flags=(-detail summary)
    [ "$run" = B ] && flags=(-detail full -pass-stats -pass-stats-top 15 -pass-stats-sort time)
    rc=0
    start=$(date +%s)
    (cd "$dir" && "$root/rivus" analyze "${flags[@]}" ./...) >"$out/$name-$run.json" 2>"$out/$name-$run.err" || rc=$?
    echo "== $name run $run exit $rc wall $(( $(date +%s) - start ))s" | tee -a "$out/summary.txt"
    jq -c '.stats | {budget_exhausted, func_timeouts, run_timeouts, adds_max_single_run, adds_total, functions, summary_elems, findings_built, duration_ms, load_dependent, func_timeout_overshoot_ms}' "$out/$name-$run.json" | tee -a "$out/summary.txt"
    jq -c '[.uncertainties[]? | select(.kind=="depth_limit") | {func, detail}]' "$out/$name-$run.json" | head -c 3000 | tee -a "$out/summary.txt"; echo | tee -a "$out/summary.txt"
    jq -c '.summary.findings // (.findings|length)' "$out/$name-$run.json" 2>/dev/null | tee -a "$out/summary.txt"
    if [ "$run" = B ]; then jq -c '.stats.packages_top' "$out/$name-B.json" | head -c 4000 | tee -a "$out/summary.txt"; echo | tee -a "$out/summary.txt"; fi
  done
done
nproc | tee -a "$out/summary.txt"
