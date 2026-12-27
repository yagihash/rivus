#!/usr/bin/env bash
# Usage: split-check.sh save <dir>
#        split-check.sh compare <dir>
# Checks that a split of a long file (G2b) does not change what rivus gives for the same input.
#   save     runs rivus on the inputs below and writes what it gives, normalized, into <dir>
#   compare  runs the same inputs and compares with what <dir> holds: exit 0 if they are the same, 1 if not (it says which input and which file
#            differ, and shows the first lines of the difference). It prints how many inputs it ran, and fails when that is none.
# Per input, <dir>/<name>/ has:
#   ir.jsonl         the neutral IR (rivus debug extract; Go inputs): functions, calls (the edges are the calls in it)
#   graph.txt        what rivus index counts: functions, call sites, edges, sites (without the time)
#   findings.json    the findings
#   uncertainties.json  the uncertainties (and the expansions and the suppressions)
#   summaries.json   the stats of the summaries (rivus analyze -pass-stats): their sizes, the changes in each pass, the passes
#   result.json      the whole result of rivus analyze, normalized
# What is left out of the comparison, because it changes from run to run: the revision and the absolute paths (the repository is written as
# <root>), the times (every key of stats that ends in _ms: duration_ms, own_spent_ms, dep_spent_ms, ...), the memory and the GC (memory_*, live_heap_max_bytes, gc_cpu_fraction, ...),
# the host (go_version), and the order of the functions of stats.packages_top that a clock sets, and stats.slowest_funcs (a list by the clock).
# Inputs: testdata/go, testdata/go-curated, testdata/ir/dart_exceptions.jsonl (-ir), and the Dart project of testdata/dart-curated
# when its dependencies are prepared (package_config.json) and rivus-dart is there. Rust is not run (the build of it needs the sandbox of the
# system): RIVUS_SPLIT_CHECK_RUST=1 adds testdata/rust-curated.
# RIVUS_SPLIT_CHECK_ROOT=<dir> takes the inputs (testdata/...) from that directory instead of the repository (the test uses it).
# RIVUS=<path> uses that rivus binary; otherwise it is built (go build ./cmd/rivus) into a temporary directory.
set -euo pipefail

mode=${1:-}
dir=${2:-}
case "$mode" in save | compare) ;; *)
  echo "usage: $0 save|compare <dir>" >&2
  exit 2
  ;;
esac
[ -n "$dir" ] || {
  echo "usage: $0 save|compare <dir>" >&2
  exit 2
}

root=$(CDPATH= cd -- "${RIVUS_SPLIT_CHECK_ROOT:-$(dirname "$0")/..}" >/dev/null && pwd -P)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/split-check.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

rivus=${RIVUS:-}
if [ -z "$rivus" ]; then
  rivus=$tmp/rivus
  (cd "$root" && go build -o "$rivus" ./cmd/rivus)
fi

# sed command that writes the repository path as <root>. The path is a fixed string: the characters that a regular expression reads (. * [ ] ^ $ \ and
# the delimiter /) are escaped, so "a.b" does not match "aXb".
root_sed="s/$(printf '%s' "$root" | sed 's/[][\.*^$/]/\\&/g')/<root>/g"

# jq filter: drops what changes from run to run.
norm='
  def drop_volatile:
    del(.target.revision, .summary.go_version, .summary.gc_cpu_fraction, .summary.live_heap_max_bytes,
        .summary.memory_peak_bytes, .summary.memory_limit_bytes, .summary.memory_limit_source, .summary.memory_limit_exceeded, .summary.memory_phases)
    | if .stats then .stats |= (del(.packages_top, .slowest_funcs) | walk(if type == "object" then with_entries(select(.key | test("_ms$") | not)) else . end)) else . end;
  drop_volatile'

# run_input <name> <kind> <path> [analyze args...]: kind go|dart|rust (a directory) or ir (a JSON Lines file).
n=0
run_input() {
  local name=$1 kind=$2 path=$3
  shift 3
  local out=$tmp/out/$name
  mkdir -p "$out"
  local rc=0
  case "$kind" in
    ir) "$rivus" analyze -pass-stats -ir "$root/$path" "$@" >"$out/raw.json" 2>"$out/err.txt" || rc=$? ;;
    *) (cd "$root/$path" && "$rivus" analyze -pass-stats -lang "$kind" "$@" >"$out/raw.json" 2>"$out/err.txt") || rc=$? ;;
  esac
  # 4 is "analysis incomplete": the result is written and is still compared.
  if [ "$rc" -ne 0 ] && [ "$rc" -ne 4 ]; then
    echo "split-check: $name: rivus analyze exited with $rc" >&2
    sed 's/^/  /' "$out/err.txt" | head -10 >&2
    exit 1
  fi
  echo "$rc" >"$out/exit-code.txt"
  sed "$root_sed" "$out/raw.json" | jq -S "$norm" >"$out/result.json"
  jq -S '.findings' "$out/result.json" >"$out/findings.json"
  jq -S '{uncertainties, expansions, suppressions}' "$out/result.json" >"$out/uncertainties.json"
  jq -S '{summary_sizes: .stats.summary_sizes, largest_summary: .stats.largest_summary, largest_summary_elems: .stats.largest_summary_elems,
          summary_elems: .stats.summary_elems, summary_steps: .stats.summary_steps, pass_changes: .stats.pass_changes,
          passes: .stats.passes, reanalyses: .stats.reanalyses, converged: .stats.converged, functions: .stats.functions}' \
    "$out/result.json" >"$out/summaries.json"
  if [ "$kind" = go ]; then
    (cd "$root/$path" && "$rivus" debug extract) | sed "$root_sed" >"$out/ir.jsonl"
    (cd "$root/$path" && "$rivus" index -db "$tmp/g-$name.bin" 2>&1 >/dev/null) | sed -nE '1s/, [0-9]+ ms\)$/)/;1s/^rivus: wrote [^ ]+ /rivus: wrote /;1p' >"$out/graph.txt" || true
  fi
  rm -f "$out/raw.json" "$out/err.txt"
  n=$((n + 1))
  echo "split-check: ran $name ($kind $path)"
}

start=$(date +%s)
run_input go go testdata/go -rules rules.yaml -rules rules.rules.yaml ./...
run_input go-curated go testdata/go-curated -rules rules.yaml -rules rules.rules.yaml ./...
run_input dart-ir ir testdata/ir/dart_exceptions.jsonl -rules "$root/testdata/ir/dart_exceptions_rules.yaml" -rules "$root/testdata/ir/dart_exceptions_rules.rules.yaml"
if [ -f "$root/testdata/dart-curated/.dart_tool/package_config.json" ] && command -v "${RIVUS_DART_EXTRACTOR:-rivus-dart}" >/dev/null; then
  run_input dart-curated dart testdata/dart-curated -rules rules.yaml -rules rules.rules.yaml
else
  echo "split-check: skipped dart-curated (no package_config.json or no Dart extractor)"
fi
if [ "${RIVUS_SPLIT_CHECK_RUST:-}" = 1 ]; then
  run_input rust-curated rust testdata/rust-curated -yes -rules rules.yaml -rules rules.rules.yaml
else
  echo "split-check: skipped rust-curated (RIVUS_SPLIT_CHECK_RUST=1 runs it)"
fi

if [ "$n" -eq 0 ]; then
  echo "split-check: no input was run" >&2
  exit 1
fi

case "$mode" in
  save)
    rm -rf "$dir"
    mkdir -p "$dir"
    cp -R "$tmp/out/." "$dir/"
    echo "split-check: saved $n inputs in $dir ($(($(date +%s) - start)) s)"
    ;;
  compare)
    [ -d "$dir" ] || {
      echo "split-check: $dir does not exist (run save first)" >&2
      exit 1
    }
    bad=0
    for d in "$tmp"/out/*/; do
      name=$(basename "$d")
      if [ ! -d "$dir/$name" ]; then
        echo "split-check: DIFFERENT $name: not in $dir"
        bad=1
        continue
      fi
      for f in "$d"*; do
        base=$(basename "$f")
        if ! cmp -s "$f" "$dir/$name/$base"; then
          echo "split-check: DIFFERENT $name/$base"
          diff -u "$dir/$name/$base" "$f" 2>/dev/null | head -20 || true
          bad=1
        fi
      done
    done
    for d in "$dir"/*/; do
      name=$(basename "$d")
      if [ ! -d "$tmp/out/$name" ]; then
        echo "split-check: DIFFERENT $name: saved but not run now"
        bad=1
        continue
      fi
      # The other way round: a file that is saved but is not written now (the loop above sees only the files of this run).
      for f in "$d"*; do
        [ -e "$f" ] || continue
        base=$(basename "$f")
        [ -e "$tmp/out/$name/$base" ] || {
          echo "split-check: DIFFERENT $name/$base: saved but not written now"
          bad=1
        }
      done
    done
    echo "split-check: compared $n inputs ($(($(date +%s) - start)) s)"
    if [ "$bad" -ne 0 ]; then
      echo "split-check: FAIL"
      exit 1
    fi
    echo "split-check: OK"
    ;;
esac
