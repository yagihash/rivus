#!/usr/bin/env bash
# Rewrite the baselines of scripts/bench/ with the numbers a run of CI measured, so that a difference between this machine and CI is fixed in one round.
# Usage: scripts/bench/from-ci.sh <run-id> [lang,lang,...]      (downloads the artifacts of the run with `gh run download`)
#        scripts/bench/from-ci.sh -d <directory of artifacts> [lang,...]   (a directory that already holds them, one directory per artifact)
# The artifacts are those of scripts/ci/pages-merge.sh (bench-flow-<lang>, bench-flow-default-<lang>-rows and bench-flow-default-<lang>-<dir>, bench-combos-<lang>-<dir>, bench-programs-<lang>, bench-axes-<lang>, bench-std-<lang> and bench-codegen-<lang>;
# the list of their names is scripts/ci/pages-artifacts.sh's, and an artifact of it that the download lacks fails the run, never skipped);
# ci.yml keeps them for a pull request too, except the combos and the default flags, which a pull request measures only when it changes them (the run of main has all):
# a run without any artifact of one of the two keeps its baselines and writes the others. The languages are those that have a bench-flow-<lang> artifact (go, dart, rust)
# unless they are given.
#
# It writes with the same `-update` of benchcmp that `make bench-baseline` and the like use (every field is rewritten from the measured counts; a language that is not
# measured is kept), into a copy first. The ratchet is not changed: the copy is checked against the baseline of the base of the pull request (the merge base with
# origin/main, or the commit in $BASE_SHA) the way CI does (`benchcmp <ratchet> -base`, with scripts/bench/loosen.json and $PR_NUMBER). When a count got worse it writes NOTHING,
# prints the counts that need an entry of loosen.json (only the user approves one; this never writes it) and exits 1. Otherwise it copies the files, prints
# `git diff --stat` and the counts that changed, item by item, before and after.
# The check is stricter than CI's: CI reads the files the change touches (scripts/ci/bench-base-mode.sh) and only warns (`-warn`) for a change of the definitions or
# the ground truth, while this always checks as in the mode fail. So a count that this reports as worse can still pass in CI as a warning; do not loosen for it
# before CI says so.
# stdout: the block for `## CI measurements` (precision and recall, the drift, the self-analysis); paste it into the body as it is. FROM_CI_BASELINES (default scripts/bench/baselines) and FROM_CI_BASE_DIR (a directory with the baselines of the base; default: taken from git) are for the test.
source "$(dirname "$0")/../ci/lib.sh"
source "$(dirname "$0")/../ci/combo-dirs.sh"
command -v jq >/dev/null || die "jq is needed"

dl_dir=""
dl_dir_run=""
if [ "${1:-}" = "-d" ]; then
  dl_dir=${2:?usage: from-ci.sh -d <directory of artifacts> [langs]}
  shift 2
else
  run=${1:?usage: from-ci.sh <run-id> [lang,lang,...]}
  dl_dir_run=$run
  shift
fi
lang_arg=${1:-}
baselines=${FROM_CI_BASELINES:-scripts/bench/baselines}

# clean: the text without its control characters (newline and tab stay)
clean() { LC_ALL=C tr -d '\000-\010\013-\037\177'; }

work=$(mktemp -d "$TMP_DIR/from-ci.XXXXXX")
trap 'rm -rf "$work"' EXIT

if [ -z "$dl_dir" ]; then
  case "$run" in '' | *[!0-9]*) die "the run id must be a number: $run" ;; esac
  dl_dir=$work/artifacts
  mkdir -p "$dl_dir"
  gh run download "$run" -p 'bench-*' -p 'self-analysis' -D "$dl_dir" || die "gh run download $run failed (does the run keep its artifacts? ci.yml uploads them for a pull request; they expire after 3 days)"
  head_sha=$(gh run view "$run" --json headSha -q .headSha 2>/dev/null || true)
  if [ -n "$head_sha" ] && [ "$head_sha" != "$(git rev-parse HEAD)" ]; then
    log "warning: the run measured $(printf '%s' "$head_sha" | clean), but HEAD is $(git rev-parse HEAD): the numbers are those of the run"
  fi
fi
[ -d "$dl_dir" ] || die "$dl_dir is not a directory"

if [ -n "$lang_arg" ]; then
  IFS=, read -ra langs <<<"$lang_arg"
else
  langs=()
  for l in go dart rust; do [ -d "$dl_dir/bench-flow-$l" ] && langs+=("$l"); done
fi
self=$dl_dir/self-analysis/self-analysis.json
# a run that measured no bench may still hold the self-analysis: its block is written, and nothing else is there to write
[ "${#langs[@]}" -gt 0 ] || [ -s "$self" ] || die "no bench-flow-<lang> artifact and no self-analysis in $dl_dir (the run kept none: it may be older than ci.yml's upload for pull requests)"

need() { [ -s "$1" ] || die "$1 is missing or empty (the run does not hold every artifact of: ${langs[*]})"; }

# The block for the `## CI measurements` of the pull request body, on stdout (everything else goes to stderr): paste it as it is. It is written for every run that kept
# anything to read, and what the run did not measure says "not measured in this run"; a file that is there but cannot be read as what it is fails here.
# The precision and recall are the table of summary.md of bench-programs-<lang>, the drift the table and the notes of drift.md of bench-flow-<lang> (both written by
# the jobs), the self-analysis its numbers and the report of scripts/ci/self-check.sh (self-check.md, a pull request only), which holds the ratio to the base.
table() { # table <awk start regex> <stop regex> <file>...: the lines of the table (header once, then the rows of every file)
  local start=$1 stop=$2 f first=1
  shift 2
  for f in "$@"; do
    awk -v start="$start" -v stop="$stop" -v first="$first" '$0 ~ start { on = 1 } stop != "" && $0 ~ stop { on = 0 } on && /^\| / { n++; if (first == 1 || n > 2) print }' "$f"
    first=0
  done
}
progs_md=() drift_md=() progs_missing=() drift_missing=()
for l in ${langs[@]+"${langs[@]}"}; do
  # an artifact that is there was measured: a summary.md it lacks is a failure, not "not measured"
  if [ -d "$dl_dir/bench-programs-$l" ]; then
    need "$dl_dir/bench-programs-$l/summary.md"
    progs_md+=("$dl_dir/bench-programs-$l/summary.md")
  else
    progs_missing+=("$l")
  fi
  # the drift runs in a pull request only when the change touches what it reads (bench_drift of scripts/ci/bench-langs.sh)
  if [ -s "$dl_dir/bench-flow-$l/drift.md" ]; then drift_md+=("$dl_dir/bench-flow-$l/drift.md"); else drift_missing+=("$l"); fi
done
prog_table=""
if [ "${#progs_md[@]}" -gt 0 ]; then
  prog_table=$(table '^### Metrics' '^#### ' "${progs_md[@]}" | clean)
  [ "$(printf '%s\n' "$prog_table" | wc -l)" -ge 3 ] || die "summary.md of bench-programs-* has no table of precision and recall"
fi
drift_table="" drift_notes=""
if [ "${#drift_md[@]}" -gt 0 ]; then
  drift_table=$(table '^### drift' '' "${drift_md[@]}" | clean)
  [ "$(printf '%s\n' "$drift_table" | wc -l)" -ge 3 ] || die "drift.md of bench-flow-* has no table of the drift counts"
  # what graphcheck could not read ("- <lang> note: ..." lines under the table)
  drift_notes=$(cat "${drift_md[@]}" | clean | grep -E '^- [a-z]+ note: ' || true)
fi
# section <table> <missing lang>...: the table, then a line for each language without it; a run without any says so once
section() {
  local t=$1 l
  shift
  if [ -z "$t" ]; then echo "- not measured in this run"; return 0; fi
  echo "$t"
  [ "$#" -eq 0 ] || echo
  for l in "$@"; do echo "- $l: not measured in this run"; done
}
{
  echo "## CI measurements"
  echo
  if [ -n "$dl_dir_run" ]; then
    echo "CI run: https://github.com/${GITHUB_REPOSITORY:-yagihash/rivus}/actions/runs/$dl_dir_run"
    echo
  fi
  echo "### programs: precision and recall (-numeric-taint)"
  echo
  section "$prog_table" ${progs_missing[@]+"${progs_missing[@]}"}
  echo
  echo "### drift (hop_is_edge, same_calls, traced_in_calls)"
  echo
  section "$drift_table" ${drift_missing[@]+"${drift_missing[@]}"}
  if [ -n "$drift_notes" ]; then
    echo
    echo "$drift_notes"
  fi
  echo
  echo "### self-analysis"
  echo
  if [ -s "$self" ]; then
    jq -r '"- summary_elems: \(.summary_elems), functions: \(.functions // "?"), per function: \(if (.functions // 0) > 0 then (.summary_elems / .functions * 100 | round / 100) else "?" end)",
      (select((.func_timeouts // 0) != 0) | "- func_timeouts: \(.func_timeouts) (functions cut by the clock: the numbers depend on the load of the machine)")' "$self" | clean
    report=$dl_dir/self-analysis/self-check.md
    if [ -s "$report" ]; then
      echo
      grep -v '^## ' "$report" | sed '/./,$!d' | clean
    else
      echo "- the ratio to the base: not measured in this run (only a pull request's CI judges it)"
    fi
  else
    echo "- not measured in this run (TestSelfAnalysisConverges runs only when the change can move the numbers)"
  fi
} | tee "$work/measurements.md"

if [ "${#langs[@]}" -eq 0 ]; then
  echo "from-ci: the run measured no bench; no baseline was touched" >&2
  exit 0
fi

# A pull request measures the default flags and the combos only when it changes them (scripts/ci/bench-langs.sh, bench_flow_default and bench_combos; a push to main always
# does). A run that has none of the artifacts of one of the two leaves its baselines as they are; a run that has some of them must have all.
have_dflt=1 have_combos=1
compgen -G "$dl_dir/bench-flow-default-*" >/dev/null || have_dflt=0
compgen -G "$dl_dir/bench-combos-*" >/dev/null || have_combos=0
[ "$have_dflt" = 1 ] || echo "from-ci: the run did not measure the default flags: baselines/flow-default and the flow_default side of combos are kept (a run of main or by hand has them)" >&2
[ "$have_combos" = 1 ] || echo "from-ci: the run did not measure the combos: the numeric side of baselines/combos is kept (a run of main or by hand has them)" >&2

# every artifact the run keeps for these languages (the list of pages-artifacts.sh; the scale watch is not a baseline) must be there: a name that does not fit fails, it is not skipped
# (the list is taken first, so that a failure of pages-artifacts.sh itself is seen)
names=$("$(dirname "$0")/../ci/pages-artifacts.sh" "${langs[@]}") || die "scripts/ci/pages-artifacts.sh failed"
[ -n "$names" ] || die "scripts/ci/pages-artifacts.sh named no artifact"
while read -r n; do
  case "$n" in
    bench-scale-*) continue ;;
    bench-flow-default-*) [ "$have_dflt" = 1 ] || continue ;;
    bench-combos-*) [ "$have_combos" = 1 ] || continue ;;
  esac
  [ -d "$dl_dir/$n" ] || die "the artifact $n (named by scripts/ci/pages-artifacts.sh) is not in $dl_dir: the run did not keep it (its upload step may have failed: a pull request's CI does not fail the job for that, and the job's annotation says so; run the failed jobs again with gh run rerun --failed, or the whole run, and use that run)"
done <<<"$names"


benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp

# combos.json and programs.json: the files of the jobs of a language are one document (merge_json of scripts/ci/lib.sh, as pages-merge.sh puts them; a language is written whole by -update)

new=$work/new
mkdir -p "$new"
# a baseline is a directory with one file per language (and direction): scripts/bench/baselines/<measure>/<lang>[-<dir>].json
files=(flow flow-default calls combos programs axes codegen std)
for f in "${files[@]}"; do if [ -d "$baselines/$f" ]; then cp -R "$baselines/$f" "$new/$f"; else mkdir "$new/$f"; fi; done

# what the languages of the run measured
combos=() combos_dflt=() progs=() progs_dflt=() axes=() codegen=() std=()
for l in "${langs[@]}"; do
  need "$dl_dir/bench-flow-$l/rows.tsv"
  need "$dl_dir/bench-flow-$l/calls.json"
  need "$dl_dir/bench-programs-$l/programs.json"
  need "$dl_dir/bench-programs-$l/default/programs.json"
  need "$dl_dir/bench-axes-$l/axes.json"
  need "$dl_dir/bench-codegen-$l/codegen.json"
  "$benchcmp" ratchet -update -rows "$dl_dir/bench-flow-$l/rows.tsv" -baseline "$new/flow" >/dev/null
  if [ "$have_dflt" = 1 ]; then
    need "$dl_dir/bench-flow-default-$l-rows/rows.tsv"
    "$benchcmp" ratchet -update -rows "$dl_dir/bench-flow-default-$l-rows/rows.tsv" -baseline "$new/flow-default" >/dev/null
  fi
  "$benchcmp" calls-ratchet -update -counts "$dl_dir/bench-flow-$l/calls.json" -baseline "$new/calls" >/dev/null
  for d in $(combo_dirs "$l"); do
    if [ "$have_combos" = 1 ]; then
      need "$dl_dir/bench-combos-$l-$d/combos.json"
      combos+=("$dl_dir/bench-combos-$l-$d/combos.json")
    fi
    if [ "$have_dflt" = 1 ]; then
      need "$dl_dir/bench-flow-default-$l-$d/combos.json"
      combos_dflt+=("$dl_dir/bench-flow-default-$l-$d/combos.json")
    fi
  done
  progs+=("$dl_dir/bench-programs-$l/programs.json")
  progs_dflt+=("$dl_dir/bench-programs-$l/default/programs.json")
  axes+=("$dl_dir/bench-axes-$l/axes.json")
  codegen+=("$dl_dir/bench-codegen-$l/codegen.json")
  need "$dl_dir/bench-std-$l/std.json"
  std+=("$dl_dir/bench-std-$l/std.json")
done
merge_json "${progs[@]}" >"$work/programs.json"
merge_json "${progs_dflt[@]}" >"$work/programs-default.json"
merge_json "${axes[@]}" >"$work/axes.json"
merge_json "${codegen[@]}" >"$work/codegen.json"
if [ "$have_combos" = 1 ]; then
  merge_json "${combos[@]}" >"$work/combos.json"
  "$benchcmp" combos-ratchet -update -counts "$work/combos.json" -baseline "$new/combos" >/dev/null
fi
if [ "$have_dflt" = 1 ]; then
  merge_json "${combos_dflt[@]}" >"$work/combos-default.json"
  "$benchcmp" combos-ratchet -update -default-flags -counts "$work/combos-default.json" -baseline "$new/combos" >/dev/null
fi
"$benchcmp" programs-ratchet -update -counts "$work/programs.json" -baseline "$new/programs" >/dev/null
"$benchcmp" programs-ratchet -update -default-flags -counts "$work/programs-default.json" -baseline "$new/programs" >/dev/null
"$benchcmp" axes-ratchet -update -counts "$work/axes.json" -baseline "$new/axes" >/dev/null
"$benchcmp" codegen-ratchet -update -counts "$work/codegen.json" -baseline "$new/codegen" >/dev/null
merge_json "${std[@]}" >"$work/std.json"
"$benchcmp" std-ratchet -update -counts "$work/std.json" -baseline "$new/std" >/dev/null

# the baselines of the base: what CI compares with (bench_ratchet_base of scripts/ci/lib.sh); a file the base does not have is not checked, as there
base_dir=${FROM_CI_BASE_DIR:-}
if [ -z "$base_dir" ]; then
  base_dir=$work/base
  mkdir -p "$base_dir"
  base_sha=${BASE_SHA:-$(git merge-base HEAD origin/main 2>/dev/null || true)}
  [ -n "$base_sha" ] || die "no base commit: git fetch origin, or set BASE_SHA"
  for f in "${files[@]}"; do
    ext=0
    bench_extract_baseline "$base_sha" "scripts/bench/baselines/$f" "$base_dir/$f" 2>/dev/null || ext=$?
    # 2: the base has none (not checked); any other failure is a failure, as in CI
    if [ "$ext" -eq 2 ]; then rm -rf "$base_dir/$f"; elif [ "$ext" -ne 0 ]; then die "could not get scripts/bench/baselines/$f of $base_sha"; fi
  done
fi

# the check: the new baselines are not worse than the base's (the judgement of CI, with loosen.json)
bad=0
check() { # check <subcommand> <file>
  local sub=$1 f=$2 out st=0
  [ -e "$base_dir/$f" ] || { log "$f: the base has none, not checked"; return 0; }
  out=$("$benchcmp" "$sub" -base "$base_dir/$f" -baseline "$new/$f" 2>&1) || st=$?
  if [ "$st" -ne 0 ]; then
    bad=1
    printf '%s: worse than the base (these counts need an entry of scripts/bench/loosen.json, which only the user approves):\n%s\n' "$f" "$(printf '%s' "$out" | clean)" >&2
  fi
}
check ratchet flow
check ratchet flow-default
check calls-ratchet calls
check combos-ratchet combos
check programs-ratchet programs
check axes-ratchet axes
check codegen-ratchet codegen
check std-ratchet std
if [ "$bad" -ne 0 ]; then
  echo "from-ci: nothing was written; loosen.json was not touched" >&2
  exit 1
fi

# every number of a baseline, one per line: <path>\t<value>
# The artifacts are input from outside: a name in them (a program, a context) can hold a control character, so every control character becomes "?" here (the tab
# too, which separates the fields) and what benchcmp prints is cleaned the same way (clean) before it reaches the terminal.
flat() { jq -r 'def safe: tostring | gsub("[\u0000-\u001f\u007f]"; "?"); [paths(scalars) as $p | [($p | map(safe) | join("/")), (getpath($p) | safe)] | join("\t")] | .[]' "$1" | sort; }
changed=0
# a baseline in the form of one file (the files of its directory put together): benchcmp reads a directory, so the old and the new are compared in that form
whole() { jq -s 'add // {}' "$1"/*.json 2>/dev/null || echo '{}'; }
for f in "${files[@]}"; do
  diff -r "$baselines/$f" "$new/$f" >/dev/null 2>&1 && continue
  changed=1
  echo "== $f" >&2
  join -t "$(printf '\t')" -a1 -a2 -e '(none)' -o 0,1.2,2.2 <(whole "$baselines/$f" | flat /dev/stdin) <(whole "$new/$f" | flat /dev/stdin) |
    awk -F'\t' '$2 != $3 { printf "  %s: %s -> %s\n", $1, $2, $3 }' >&2
  rm -rf "$baselines/$f"
  mkdir -p "$baselines"
  cp -R "$new/$f" "$baselines/$f"
done
if [ "$changed" -eq 0 ]; then
  echo "from-ci: the baselines already hold the numbers of the run (nothing changed)" >&2
  exit 0
fi
git diff --stat -- "$baselines" >&2 || true
