#!/usr/bin/env bash
# Finds a ratchet failure of the bench before the push: it runs the same scripts as the jobs of CI and fails the same way. Usage:
#   scripts/bench/precheck.sh [-l go,dart,rust] [-p flow,combos] [-d arg,ret,...] [-t seconds] [output directory (default: bench-out/precheck)]
#   scripts/bench/precheck.sh -only go:async,rust:flow,self [-t seconds] [output directory]
# -only  runs exactly these cells, one command each, so that a measurement too long for one call (a sandbox's background command ends at 10 minutes) is run in pieces:
#     <lang>:<direction> (one combos cell, as -l <lang> -p combos -d <direction>), <lang>:flow (bench-flow.sh for the language) and self (TestSelfAnalysisConverges).
#     Every cell is the same measurement and ratchet as in a full run (a full run is the union of its cells); only the choice differs. It cannot be mixed with -l, -p and -d.
#     The cells of a full run: for each language `<lang>:flow` and `<lang>:<d>` for every d of combo-dirs.sh (go: arg ret xmod async dyn nest try), and `self` when the diff touches internal/taint, internal/valuecalls, internal/sg, internal/packs (and its files/), internal/model/builtin or cmd/rivus.
# -t  seconds one cell may take (default: none). A cell over it is stopped and counted as failed ("did not finish": exit 1), never as passed. Whatever ends the script
#     before its cells are done (a signal, such as the end of a sandbox's time) also ends it with exit 124 and "did not finish", never with 0.
# -l  languages (default: the ones scripts/ci/bench-langs.sh picks from the files this branch changed against origin/main, as the pull request's CI does; the measurement
#     runs on the working tree, so the uncommitted changes (and new files that are not ignored) count too)
# -p  parts (default flow,combos, and self when the diff touches internal/taint, internal/valuecalls, internal/sg, internal/packs, internal/model/builtin or cmd/rivus): self runs TestSelfAnalysisConverges on the base (the merge base) and on this tree,
#     one after the other (the pull request's CI runs with -short and skips it), prints the time, summary_elems, functions and summary_elems per function of both for `## precheck`, and judges the ratio:
#     more than 5% more summary_elems than the base is a warning (the body says which function's summary grew and why), more than 15% fails (the user's approval is needed: stop and ask), unless summary_elems per function did not grow
#     (the code of rivus grew, not the work for each function). It also fails when summary_elems is above SELF_MAX_ELEMS=193000 (the last stop before the 300 s clock of the test) or the test fails;
#     the reference of 2026-12-20 is 81 s, 154500 and 4074 functions (37.93 per function). SELF_BASE_ELEMS and SELF_BASE_FUNCS give the base's numbers when you have them already. The time moves with the load of the machine, so above SELF_NOTE_SECONDS=187 it only warns (a mark to measure memos). flow runs scripts/ci/bench-flow.sh (the flow of values and the calls, ratchets baselines/flow and baselines/calls; the job bench-flow),
#     combos runs scripts/ci/bench-combos-measure.sh once per direction (ratchet baselines/combos; the jobs bench-combos)
# -d  directions of the combos (default: every one that CI measures for the language, combo-dirs.sh)
# $BASE_SHA is the merge base with origin/main (fetched first; when the fetch fails it warns and goes on with the origin/main it has), so "the baseline must not be worse than the base's" is checked as in a pull request.
# Only one precheck runs on the whole machine at a time (the user, 2026-12-20: the measurements made the Mac so heavy that the other tasks stopped), and it uses at most PRECHECK_CORES cores (default 4):
#     the lock is the directory PRECHECK_LOCK_DIR (default <the system's tmp>/claude/rivus-precheck.lock: the one place that every worktree, every agent's sandbox and the user can write, which
#     $TMPDIR and a worktree are not), taken with mkdir. A run that finds it taken waits and says who holds it and for how long (every PRECHECK_LOCK_REPORT=30 s), up to PRECHECK_LOCK_WAIT=7200 s
#     (then exit 2). The owner writes the time into <lock>/heartbeat every PRECHECK_LOCK_BEAT=30 s; a lock that has not been renewed for PRECHECK_LOCK_STALE=180 s is taken as left by a dead run and is broken
#     (a pid cannot be tested: a sandbox cannot see the processes of another). The cores: GOMAXPROCS (what rivus, benchcmp and go test use; benchcmp's own -workers default 4 is shared by it),
#     CARGO_BUILD_JOBS and RAYON_NUM_THREADS are set to PRECHECK_CORES (one you set yourself lower is kept).
#     Run only what the change needs: `-only go:async,self` (the cells of -only are the same measurements as in a full run), not the whole set; and run one at a time, never in the background beside another measurement.
# A part that fails does not stop the others; the exit status is 1 when any failed. Not covered: bench-std, bench-programs, bench-axes, bench-flow-default (their own scripts in scripts/ci/).
# A ratchet that says "better than the baseline" is fixed by the command it prints (benchcmp ... -update, or `make bench-baseline`), in the same commit.
# On macOS it also makes up for what a sandbox or an old Command Line Tools lacks (it changes nothing on Linux; of the variables it sets only when they are empty):
# `make` is always `gmake` when gmake exists (the scripts call `make`, and /usr/bin/make may be stopped or too old; a working make is replaced too), cargo and rustc come from rustup with the pinned nightly, DEVELOPER_DIR and SDKROOT point to the Command Line Tools' MacOSX.sdk (its newest SDK's
# .tbd files are not read by its ld). The Rust extractor (RIVUS_RUST_EXTRACTOR) and RIVUS_UNSAFE_HOST_EXEC=1 are yours to set, as for bench-flow.
set -euo pipefail
ROOT=$(CDPATH= cd -- "$(dirname "${BASH_SOURCE[0]}")/../.." >/dev/null && pwd)
cd "$ROOT"
source scripts/ci/combo-dirs.sh

langs=
parts=flow,combos
parts_given=
dirs=
only=
limit=
usage() { echo "usage: scripts/bench/precheck.sh [-l langs] [-p flow,combos] [-d directions] [-t seconds] [output directory]  |  -only <lang>:<direction|flow>,...,self [-t seconds] [output directory]" >&2; exit 2; }
# -only is a long option: take it out before getopts
args=()
while [ $# -gt 0 ]; do
  case $1 in
    -only) [ $# -ge 2 ] || usage; only=$2; shift 2 ;;
    -only=*) only=${1#-only=}; shift ;;
    *) args+=("$1"); shift ;;
  esac
done
set -- ${args[@]+"${args[@]}"}
while getopts l:p:d:t: opt; do
  case $opt in
    l) langs=$OPTARG ;;
    p) parts=$OPTARG; parts_given=1 ;;
    d) dirs=$OPTARG ;;
    t) limit=$OPTARG ;;
    *) usage ;;
  esac
done
shift $((OPTIND - 1))
case $limit in '' | *[!0-9]* ) [ -z "$limit" ] || usage ;; esac
[ "${limit:-1}" -gt 0 ] || usage
if [ -n "$only" ] && { [ -n "$langs" ] || [ -n "$parts_given" ] || [ -n "$dirs" ]; }; then echo "precheck: -only cannot be mixed with -l, -p and -d" >&2; usage; fi
out=${1:-bench-out/precheck}

git fetch -q origin main 2>/dev/null || echo "precheck: warning: could not fetch origin/main; the base may be older than CI's" >&2
base=$(git merge-base origin/main HEAD 2>/dev/null || true)
# the cells of -only: checked here, once (a cell CI does not measure is a mistake, not a pass)
cells=()
if [ -n "$only" ]; then
  for c in ${only//,/ }; do
    case $c in
      self) ;;
      *:*)
        cl=${c%%:*}; cd_=${c#*:}
        case $cl in go | dart | rust) ;; *) echo "precheck: -only: unknown language in '$c'" >&2; usage ;; esac
        # read into a variable first: a `| grep -q` that closes the pipe early fails under pipefail
        known=" flow $(combo_dirs "$cl" | tr '\n' ' ')"
        if [[ $known != *" $cd_ "* ]]; then echo "precheck: -only: '$c' is not a cell that CI measures (a direction of combo-dirs.sh, or flow)" >&2; usage; fi
        case ",$langs," in *,"$cl",*) ;; *) langs=${langs:+$langs,}$cl ;; esac ;;
      *) echo "precheck: -only: '$c' is not <lang>:<direction|flow> or self" >&2; usage ;;
    esac
    cells+=("$c")
  done
  [ ${#cells[@]} -gt 0 ] || usage
  [ -n "$langs" ] || langs=go # only self: no language to measure, the variable is read by the scripts it does not run
fi
if [ -z "$langs" ]; then
  if [ -n "$base" ]; then
    # the working tree against the base (committed, staged and unstaged changes), and the files git does not track yet
    sel=$({ git diff --name-only "$base"; git ls-files --others --exclude-standard; } | scripts/ci/bench-langs.sh)
  else
    sel=$(scripts/ci/bench-langs.sh --all)
  fi
  langs=$(printf '%s\n' "$sel" | sed -n 's/^bench_langs=//p' | tr -d '[]"')
fi
if [ -z "$parts_given" ] && [ -n "$base" ]; then
  if [ -n "$({ git diff --name-only "$base"; git ls-files --others --exclude-standard; } | grep -E '^(internal/(taint|valuecalls|sg|packs)/|internal/model/builtin/|cmd/rivus/)' || true)" ]; then parts=flow,combos,self; fi
fi
[ -n "$langs" ] || { echo "precheck: no language to measure" >&2; exit 2; }
export BENCH_LANGS=$langs
[ -z "$base" ] || export BASE_SHA=$base

# the machine-wide lock and the cores (after the arguments are checked: a wrong call does not wait)
cores=${PRECHECK_CORES:-4}
case $cores in '' | *[!0-9]* | 0) echo "precheck: PRECHECK_CORES must be a positive number: '$cores'" >&2; exit 2 ;; esac
export GOMAXPROCS=$cores CARGO_BUILD_JOBS=$cores RAYON_NUM_THREADS=$cores
if [ -z "${PRECHECK_LOCK_DIR:-}" ]; then
  # /private/tmp is where a sandbox of the agents may write on macOS (/tmp is its symlink, not writable itself)
  sysTmp=/tmp; [ ! -d /private/tmp ] || sysTmp=/private/tmp
  mkdir -p "$sysTmp/claude" 2>/dev/null || true
  PRECHECK_LOCK_DIR=$sysTmp/claude/rivus-precheck.lock
fi
lock=$PRECHECK_LOCK_DIR
beat_pid=
have_lock=
now() { date +%s; }
lock_age() { # lock_age: seconds since the owner's last heartbeat (the lock directory's own time when there is none yet)
  local t
  t=$(cat "$lock/heartbeat" 2>/dev/null || true)
  case $t in '' | *[!0-9]*) t=$(stat -c %Y "$lock" 2>/dev/null || stat -f %m "$lock" 2>/dev/null || now) ;; esac
  echo $(( $(now) - t ))
}
release_lock() {
  [ -z "$beat_pid" ] || { kill "$beat_pid" 2>/dev/null || true; wait "$beat_pid" 2>/dev/null || true; beat_pid=; }
  if [ -n "$have_lock" ]; then rm -rf "$lock"; have_lock=; fi
}
acquire_lock() {
  local waited=0 max=${PRECHECK_LOCK_WAIT:-7200} stale=${PRECHECK_LOCK_STALE:-180} rep=${PRECHECK_LOCK_REPORT:-30} g
  while ! mkdir "$lock" 2>/dev/null; do
    if [ -d "$lock" ] && [ "$(lock_age)" -gt "$stale" ]; then
      # one waiter wins the move; the lock it took is the one that was stale
      g=$lock.stale.$$
      if mv "$lock" "$g" 2>/dev/null; then echo "precheck: the lock was not renewed for more than ${stale} s (a run that died): taken over" >&2; rm -rf "$g"; fi
      continue
    fi
    if [ "$waited" -ge "$max" ]; then echo "precheck: gave up waiting for the lock $lock after ${waited} s" >&2; exit 2; fi
    if [ $((waited % rep)) -eq 0 ]; then echo "precheck: another precheck runs on this machine ($(cat "$lock/owner" 2>/dev/null || echo unknown)): waiting for $lock (${waited} s so far)" >&2; fi
    sleep 1; waited=$((waited + 1))
  done
  have_lock=1
  now >"$lock/heartbeat"
  echo "${USER:-?}@$(hostname -s 2>/dev/null || echo ?) pid $$ since $(date '+%H:%M:%S')" >"$lock/owner"
  # the heartbeat stops with its owner: a precheck killed without its EXIT trap (SIGKILL) must not leave a writer that keeps the lock fresh for ever
  local owner=$$
  ( while sleep "${PRECHECK_LOCK_BEAT:-30}"; do kill -0 "$owner" 2>/dev/null || exit 0; now >"$lock/heartbeat" 2>/dev/null || exit 0; done ) & beat_pid=$!
  if [ "$waited" -gt 0 ]; then echo "precheck: got the lock after ${waited} s" >&2; fi
}
shim=$(mktemp -d "${TMPDIR:-/tmp}/precheck.XXXXXX")
trap 'release_lock; rm -rf "$shim"' EXIT
acquire_lock
if [ "$(uname -s)" = Darwin ]; then
  # the sandbox stops /usr/bin/make; CI's scripts call `make`
  if command -v gmake >/dev/null 2>&1; then ln -s "$(command -v gmake)" "$shim/make"; fi
  if ! command -v cargo >/dev/null 2>&1 && command -v rustup >/dev/null 2>&1; then
    tc=$(sed -n 's/^channel *= *"\(.*\)"/\1/p' extractor/rust/rust-toolchain.toml)
    for t in cargo rustc; do
      printf '#!/bin/sh\ntc=%s\ncase "$1" in +*) tc=${1#+}; shift;; esac\nexec %s run "$tc" %s "$@"\n' "$tc" "$(command -v rustup)" "$t" >"$shim/$t"
      chmod +x "$shim/$t"
    done
  fi
  clt=/Library/Developer/CommandLineTools
  if [ -z "${DEVELOPER_DIR:-}" ] && [ -d "$clt" ]; then export DEVELOPER_DIR=$clt; fi
  if [ -z "${SDKROOT:-}" ] && [ -d "$clt/SDKs/MacOSX.sdk" ]; then export SDKROOT=$clt/SDKs/MacOSX.sdk; fi
fi
export PATH="$shim:$PATH"
# dart pub writes into its cache (active_roots): a cache that cannot be written (read-only, as the operator's in a sandbox) is copied under
# $TMPDIR and used from there. A cache that can be written is used as it is. Only what dart pub may write is copied (active_roots, hosted-hashes, ...);
# hosted, the bulk of it (tens of MB), is linked to the original: pub only reads the packages in it (offline, everything is cached), and the link is
# made again on every run, so it cannot be out of date.
pub_cache_copy() { # pub_cache_copy <from> <to>
  local e
  mkdir "$2" || return 1
  for e in "$1"/* "$1"/.[!.]*; do
    [ -e "$e" ] || continue
    if [ "${e##*/}" = hosted ]; then ln -s "$e" "$2/hosted"; else cp -R "$e" "$2/" || return 1; fi
  done
}
case ",$langs," in
  *,dart,*)
    pc=${PUB_CACHE:-${HOME:-/nonexistent}/.pub-cache}
    # the links of the copy point at $pc from another directory: a relative path would break them
    if [ -d "$pc" ]; then pc=$(CDPATH= cd -- "$pc" >/dev/null && pwd -P); fi
    if [ -d "$pc" ] && ! { : >"$pc/.precheck-w.$$"; } 2>/dev/null; then
      if pub_cache_copy "$pc" "$shim/pub-cache" 2>/dev/null; then
        chmod -R u+w "$shim/pub-cache"/* 2>/dev/null || true
        export PUB_CACHE=$shim/pub-cache
        echo "precheck: the pub cache $pc is read-only: using a copy ($PUB_CACHE)" >&2
      else
        echo "precheck: warning: the pub cache $pc is read-only and could not be copied; dart pub may fail" >&2
      fi
    else
      rm -f "$pc/.precheck-w.$$" 2>/dev/null || true
    fi
    ;;
esac

# self_measure <directory> <log>: runs TestSelfAnalysisConverges in the directory and sets self_secs, self_elems and self_funcs (self_funcs is empty
# when the test of that tree does not print the number of functions)
self_measure() {
  local dir=$1 log=$2
  mkdir -p "$(dirname "$log")"
  (cd "$dir" && go test ./cmd/rivus -run '^TestSelfAnalysisConverges$' -count=1 -v -timeout 600s) >"$log" 2>&1 || { cat "$log" >&2; echo "precheck: the self-analysis did not finish or converge" >&2; return 1; }
  self_secs=$(sed -n 's/^--- PASS: TestSelfAnalysisConverges (\([0-9.]*\)s)$/\1/p' "$log")
  self_elems=$(sed -n 's/.*summary_elems=\([0-9][0-9.e+]*\).*/\1/p' "$log" | tail -1)
  self_funcs=$(sed -n 's/.* functions=\([0-9][0-9.e+]*\).*/\1/p' "$log" | tail -1)
  if [ -z "$self_secs" ] || [ -z "$self_elems" ]; then cat "$log" >&2; echo "precheck: could not read the time or summary_elems of the self-analysis (the test skipped?)" >&2; return 1; fi
}

# self_verdict <elems> <functions> <base elems> <base functions>: the judgement of the self-analysis, from numbers only (the functions may be empty).
#   - over SELF_MAX_ELEMS (the last stop before the 300 s clock of the test): fails.
#   - against the base: more than SELF_WARN_PERCENT (5) % more summary_elems needs the pull request body to say which function's summary grew and why (a warning);
#     more than SELF_FAIL_PERCENT (15) % fails: the user approves it, so stop and ask.
#   - a change that only adds rivus's own code is let through when summary_elems per function (summary_elems / functions) did not grow.
self_verdict() {
  local e=$1 f=$2 be=$3 bf=$4 pct pf
  awk -v e="$e" -v me="${SELF_MAX_ELEMS:-193000}" 'BEGIN { exit !(e+0 <= me+0) }' ||
    { echo "precheck: summary_elems is over the limit (${SELF_MAX_ELEMS:-193000}): do not mark the pull request ready; stop and ask" >&2; return 1; }
  [ -n "$be" ] || return 0
  pct=$(awk -v e="$e" -v b="$be" 'BEGIN { printf "%.1f", (e - b) * 100 / b }')
  pf=
  if [ -n "$f" ] && [ -n "$bf" ]; then pf=$(awk -v e="$e" -v f="$f" -v b="$be" -v bf="$bf" 'BEGIN { printf "%.1f", ((e / f) / (b / bf) - 1) * 100 }'); fi
  echo "precheck: self-analysis against the base: summary_elems ${be} -> ${e} (${pct}%)${pf:+, per function $(awk -v e="$e" -v f="$f" 'BEGIN { printf "%.2f", e / f }') vs $(awk -v b="$be" -v bf="$bf" 'BEGIN { printf "%.2f", b / bf }') (${pf}%)}" >&2
  if awk -v p="$pct" -v w="${SELF_WARN_PERCENT:-5}" 'BEGIN { exit !(p+0 <= w+0) }'; then return 0; fi
  if [ -n "$pf" ] && awk -v p="$pf" 'BEGIN { exit !(p+0 <= 0) }'; then
    echo "precheck: summary_elems grew ${pct}% but not per function (${pf}%): the code grew, not the work for each function; write both in ## precheck" >&2
    return 0
  fi
  if awk -v p="$pct" -v w="${SELF_FAIL_PERCENT:-15}" 'BEGIN { exit !(p+0 > w+0) }'; then
    echo "precheck: summary_elems grew ${pct}% (over ${SELF_FAIL_PERCENT:-15}%) and per function did not fall: the user's approval is needed; do not mark the pull request ready, stop and ask" >&2
    return 1
  fi
  echo "precheck: warning: summary_elems grew ${pct}% (over ${SELF_WARN_PERCENT:-5}%): write in the pull request body which function's summary grew, and why" >&2
}

# self_analysis: the time and summary_elems of TestSelfAnalysisConverges on this tree and on the base (the merge base, run one after the other so that the load is
# the same), and their ratio. The time never fails.
self_analysis() {
  local bdir
  self_measure "$ROOT" "$out/self-analysis.log" || return 1
  local secs=$self_secs elems=$self_elems funcs=$self_funcs
  local be=${SELF_BASE_ELEMS:-} bf=${SELF_BASE_FUNCS:-} bsecs=
  if [ -z "$be" ] && [ -n "$base" ]; then
    bdir=$shim/self-base
    mkdir -p "$bdir"
    if git archive "$base" | tar -x -C "$bdir" && self_measure "$bdir" "$out/self-analysis-base.log"; then
      be=$self_elems; bf=$self_funcs; bsecs=$self_secs
    else
      echo "precheck: warning: the base could not be measured: only the limit is checked" >&2
    fi
    rm -rf "$bdir"
  fi
  echo "precheck: self-analysis: ${secs} s, summary_elems=${elems}${funcs:+, functions=${funcs}, per function $(awk -v e="$elems" -v f="$funcs" 'BEGIN { printf "%.2f", e / f }')}${bsecs:+ (base ${bsecs} s)} (limit ${SELF_MAX_ELEMS:-193000} summary_elems; reference of 2026-12-20: 81 s, 154500, 4074 functions, 37.93 per function)" >&2
  if awk -v s="$secs" -v n="${SELF_NOTE_SECONDS:-187}" 'BEGIN { exit !(s+0 > n+0) }'; then
    echo "precheck: warning: ${secs} s is above ${SELF_NOTE_SECONDS:-187} s, the mark to measure memos (the time moves with the load of the machine, so this does not fail)" >&2
  fi
  self_verdict "$elems" "$funcs" "$be" "$bf"
}

status=0
# Every cell runs in the background, in a process group of its own (set -m), for two reasons: a cell is stopped with its whole group (the test binary under
# `go test`, the children of a script), not only its direct children, so that no measurement is left behind to fight the next run for the output directory;
# and bash runs the trap of a signal only when the foreground command ends, so a foreground cell would delay the exit 124 of a sandbox's time limit until the cell is over.
set -m
cell_pid= cell_dog=
stop_cell() { # stop_cell: the running cell's whole group and its watchdog (both may be gone already)
  [ -z "$cell_dog" ] || kill -TERM -- "-$cell_dog" 2>/dev/null || true
  if [ -n "$cell_pid" ]; then
    kill -TERM -- "-$cell_pid" 2>/dev/null || true
    sleep 1
    kill -KILL -- "-$cell_pid" 2>/dev/null || true
  fi
  cell_pid= cell_dog=
}
# the script ended before its cells did (a signal): that is not a pass, and nothing is left running
on_signal() { trap - TERM INT HUP; stop_cell; echo "== precheck: did not finish (stopped by a signal): the cells above are not all of them" >&2; exit 124; }
trap on_signal TERM INT HUP
run() {
  echo "== precheck: $*" >&2
  local rc=0 mark=$shim/timeout.$$.$RANDOM
  "$@" </dev/null & cell_pid=$!
  if [ -n "$limit" ]; then
    # a watchdog stops the cell's group when it is over the limit; the cell is then failed, not passed
    ( sleep "$limit"; : >"$mark"; kill -TERM -- "-$cell_pid" 2>/dev/null ) & cell_dog=$!
  fi
  wait "$cell_pid" || rc=$?
  if [ -n "$cell_dog" ]; then
    kill -TERM -- "-$cell_dog" 2>/dev/null || true
    wait "$cell_dog" 2>/dev/null || true
  fi
  if [ -e "$mark" ]; then
    # what ignored TERM does not outlive the cell
    sleep 1; kill -KILL -- "-$cell_pid" 2>/dev/null || true
    status=1; echo "== precheck: FAILED: did not finish within ${limit} s: $*" >&2
  elif [ "$rc" -ne 0 ]; then status=1; echo "== precheck: FAILED: $*" >&2; fi
  cell_pid= cell_dog=
  return 0
}
run_flow() { BENCH_LANGS=$1 BENCH_COMBOS=without run scripts/ci/bench-flow.sh "$out/flow${2:-}"; }
run_combos() { BENCH_LANGS=$1 BENCH_COMBOS_DIR=$2 run scripts/ci/bench-combos-measure.sh "$out/combos-$1-$2"; }
if [ -n "$only" ]; then
  for c in "${cells[@]}"; do
    case $c in
      self) run self_analysis ;;
      *:flow) run_flow "${c%%:*}" "-${c%%:*}" ;;
      *) run_combos "${c%%:*}" "${c#*:}" ;;
    esac
  done
else
  case ",$parts," in
    *,flow,*) run_flow "$langs" ;;
  esac
  case ",$parts," in
    *,combos,*)
      for l in ${langs//,/ }; do
        for d in ${dirs:+${dirs//,/ }} $([ -n "$dirs" ] || combo_dirs "$l"); do
          run_combos "$l" "$d"
        done
      done
      ;;
  esac
  case ",$parts," in
    *,self,*) run self_analysis ;;
  esac
fi
[ "$status" -eq 0 ] && echo "== precheck: ok" >&2 || echo "== precheck: a ratchet or a measurement failed (see above)" >&2
exit "$status"
