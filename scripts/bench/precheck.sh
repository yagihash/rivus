#!/usr/bin/env bash
# Finds a ratchet failure of the bench before the push: it runs the same scripts as the jobs of CI and fails the same way. Usage:
#   scripts/bench/precheck.sh [-l go,dart,rust] [-p flow,combos] [-d arg,ret,...] [output directory (default: bench-out/precheck)]
# -l  languages (default: the ones scripts/ci/bench-langs.sh picks from the files this branch changed against origin/main, as the pull request's CI does; the measurement
#     runs on the working tree, so the uncommitted changes (and new files that are not ignored) count too)
# -p  parts (default flow,combos, and self when the diff touches internal/taint, internal/valuecalls or internal/sg): self runs TestSelfAnalysisConverges once
#     (the pull request's CI runs with -short and skips it), prints its time and summary_elems for `## precheck`, and fails only when summary_elems is above SELF_MAX_ELEMS=150200 or the test fails (its own 300 s clock);
#     the reference of 2026-12-17 is 124.90 s and 100133. Over that the pull request is not marked ready: stop and ask. The time moves with the load of the machine, so above SELF_NOTE_SECONDS=187 it only warns (a mark to measure memos). flow runs scripts/ci/bench-flow.sh (the flow of values and the calls, ratchets baselines/flow and baselines/calls; the job bench-flow),
#     combos runs scripts/ci/bench-combos-measure.sh once per direction (ratchet baselines/combos; the jobs bench-combos)
# -d  directions of the combos (default: every one that CI measures for the language, combo-dirs.sh)
# $BASE_SHA is the merge base with origin/main (fetched first; when the fetch fails it warns and goes on with the origin/main it has), so "the baseline must not be worse than the base's" is checked as in a pull request.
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
while getopts l:p:d: opt; do
  case $opt in
    l) langs=$OPTARG ;;
    p) parts=$OPTARG; parts_given=1 ;;
    d) dirs=$OPTARG ;;
    *) echo "usage: scripts/bench/precheck.sh [-l langs] [-p flow,combos] [-d directions] [output directory]" >&2; exit 2 ;;
  esac
done
shift $((OPTIND - 1))
out=${1:-bench-out/precheck}

git fetch -q origin main 2>/dev/null || echo "precheck: warning: could not fetch origin/main; the base may be older than CI's" >&2
base=$(git merge-base origin/main HEAD 2>/dev/null || true)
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
  if [ -n "$({ git diff --name-only "$base"; git ls-files --others --exclude-standard; } | grep -E '^internal/(taint|valuecalls|sg)/' || true)" ]; then parts=flow,combos,self; fi
fi
[ -n "$langs" ] || { echo "precheck: no language to measure" >&2; exit 2; }
export BENCH_LANGS=$langs
[ -z "$base" ] || export BASE_SHA=$base

shim=$(mktemp -d "${TMPDIR:-/tmp}/precheck.XXXXXX")
trap 'rm -rf "$shim"' EXIT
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

# self_analysis: the time and summary_elems of TestSelfAnalysisConverges; only summary_elems (and the test itself) can fail
self_analysis() {
  local log=$out/self-analysis.log secs elems
  mkdir -p "$out"
  go test ./cmd/rivus -run '^TestSelfAnalysisConverges$' -count=1 -v -timeout 600s >"$log" 2>&1 || { cat "$log" >&2; echo "precheck: the self-analysis did not finish or converge" >&2; return 1; }
  secs=$(sed -n 's/^--- PASS: TestSelfAnalysisConverges (\([0-9.]*\)s)$/\1/p' "$log")
  elems=$(sed -n 's/.*summary_elems=\([0-9][0-9.e+]*\).*/\1/p' "$log" | tail -1)
  if [ -z "$secs" ] || [ -z "$elems" ]; then cat "$log" >&2; echo "precheck: could not read the time or summary_elems of the self-analysis (the test skipped?)" >&2; return 1; fi
  echo "precheck: self-analysis: ${secs} s, summary_elems=${elems} (limit ${SELF_MAX_ELEMS:-150200} summary_elems; reference 124.90 s, 100133)" >&2
  if awk -v s="$secs" -v n="${SELF_NOTE_SECONDS:-187}" 'BEGIN { exit !(s+0 > n+0) }'; then
    echo "precheck: warning: ${secs} s is above ${SELF_NOTE_SECONDS:-187} s, the mark to measure memos (the time moves with the load of the machine, so this does not fail)" >&2
  fi
  awk -v e="$elems" -v me="${SELF_MAX_ELEMS:-150200}" 'BEGIN { exit !(e+0 <= me+0) }' ||
    { echo "precheck: summary_elems is over the limit: do not mark the pull request ready; stop and ask" >&2; return 1; }
}

status=0
run() {
  echo "== precheck: $*" >&2
  "$@" || { status=1; echo "== precheck: FAILED: $*" >&2; }
}
case ",$parts," in
  *,flow,*) BENCH_COMBOS=without run scripts/ci/bench-flow.sh "$out/flow" ;;
esac
case ",$parts," in
  *,combos,*)
    for l in ${langs//,/ }; do
      for d in ${dirs:+${dirs//,/ }} $([ -n "$dirs" ] || combo_dirs "$l"); do
        BENCH_LANGS=$l BENCH_COMBOS_DIR=$d run scripts/ci/bench-combos-measure.sh "$out/combos-$l-$d"
      done
    done
    ;;
esac
case ",$parts," in
  *,self,*) run self_analysis ;;
esac
[ "$status" -eq 0 ] && echo "== precheck: ok" >&2 || echo "== precheck: a ratchet or a measurement failed (see above)" >&2
exit "$status"
