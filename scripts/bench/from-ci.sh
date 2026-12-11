#!/usr/bin/env bash
# Rewrite the baselines of scripts/bench/ with the numbers a run of CI measured, so that a difference between this machine and CI is fixed in one round.
# Usage: scripts/bench/from-ci.sh <run-id> [lang,lang,...]      (downloads the artifacts of the run with `gh run download`)
#        scripts/bench/from-ci.sh -d <directory of artifacts> [lang,...]   (a directory that already holds them, one directory per artifact)
# The artifacts are those of scripts/ci/pages-merge.sh (bench-flow-<lang>, bench-flow-default-<lang>, bench-combos-<lang>-<dir>, bench-programs-<lang>, bench-std);
# ci.yml keeps them for a pull request too. The languages are those that have a bench-flow-<lang> artifact (go, dart, rust) unless they are given.
#
# It writes with the same `-update` of benchcmp that `make bench-baseline` and the like use (every field is rewritten from the measured counts; a language that is not
# measured is kept), into a copy first. The ratchet is not changed: the copy is checked against the baseline of the base of the pull request (the merge base with
# origin/main, or the commit in $BASE_SHA) the way CI does (`benchcmp <ratchet> -base`, with scripts/bench/loosen.json and $PR_NUMBER). When a count got worse it writes NOTHING,
# prints the counts that need an entry of loosen.json (only the user approves one; this never writes it) and exits 1. Otherwise it copies the files, prints
# `git diff --stat` and the counts that changed, item by item, before and after.
# FROM_CI_BASELINES (default scripts/bench) and FROM_CI_BASE_DIR (a directory with the baselines of the base; default: taken from git) are for the test.
source "$(dirname "$0")/../ci/lib.sh"
source "$(dirname "$0")/../ci/combo-dirs.sh"
command -v jq >/dev/null || die "jq is needed"

dl_dir=""
if [ "${1:-}" = "-d" ]; then
  dl_dir=${2:?usage: from-ci.sh -d <directory of artifacts> [langs]}
  shift 2
else
  run=${1:?usage: from-ci.sh <run-id> [lang,lang,...]}
  shift
fi
lang_arg=${1:-}
baselines=${FROM_CI_BASELINES:-scripts/bench}

work=$(mktemp -d "$TMP_DIR/from-ci.XXXXXX")
trap 'rm -rf "$work"' EXIT

if [ -z "$dl_dir" ]; then
  case "$run" in '' | *[!0-9]*) die "the run id must be a number: $run" ;; esac
  dl_dir=$work/artifacts
  mkdir -p "$dl_dir"
  gh run download "$run" -p 'bench-*' -D "$dl_dir" || die "gh run download $run failed (does the run keep its artifacts? ci.yml uploads them for a pull request; they expire after 3 days)"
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
[ "${#langs[@]}" -gt 0 ] || die "no bench-flow-<lang> artifact in $dl_dir (the run kept none: it may be older than ci.yml's upload for pull requests)"

need() { [ -s "$1" ] || die "$1 is missing or empty (the run does not hold every artifact of: ${langs[*]})"; }

benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp

# combos.json and programs.json: the files of the jobs of a language are one document, as scripts/ci/pages-merge.sh puts them (a language is written whole by -update)
merge_json() {
  jq -s 'def u($k): [.[][$k] // []] | add | unique;
    {rivus_flags: .[0].rivus_flags, languages: u("languages"), no_truth: u("no_truth"),
     flow: (map(.flow // {}) | add), calls: ([.[].calls // empty] | if length > 0 then add else null end), out_of_scope: (map(.out_of_scope // {}) | add)}' "$@"
}

new=$work/new
mkdir -p "$new"
files=(baseline.json baseline-default.json calls-baseline.json combos-baseline.json programs-baseline.json std-baseline.json)
for f in "${files[@]}"; do cp "$baselines/$f" "$new/$f"; done

# what the languages of the run measured
combos=() combos_dflt=() progs=() progs_dflt=()
for l in "${langs[@]}"; do
  need "$dl_dir/bench-flow-$l/rows.tsv"
  need "$dl_dir/bench-flow-$l/calls.json"
  need "$dl_dir/bench-flow-default-$l/rows.tsv"
  need "$dl_dir/bench-flow-default-$l/combos.json"
  need "$dl_dir/bench-programs-$l/programs.json"
  need "$dl_dir/bench-programs-$l/default/programs.json"
  "$benchcmp" ratchet -update -rows "$dl_dir/bench-flow-$l/rows.tsv" -baseline "$new/baseline.json" >/dev/null
  "$benchcmp" ratchet -update -rows "$dl_dir/bench-flow-default-$l/rows.tsv" -baseline "$new/baseline-default.json" >/dev/null
  "$benchcmp" calls-ratchet -update -counts "$dl_dir/bench-flow-$l/calls.json" -baseline "$new/calls-baseline.json" >/dev/null
  for d in $(combo_dirs "$l"); do
    need "$dl_dir/bench-combos-$l-$d/combos.json"
    combos+=("$dl_dir/bench-combos-$l-$d/combos.json")
  done
  combos_dflt+=("$dl_dir/bench-flow-default-$l/combos.json")
  progs+=("$dl_dir/bench-programs-$l/programs.json")
  progs_dflt+=("$dl_dir/bench-programs-$l/default/programs.json")
done
merge_json "${combos[@]}" >"$work/combos.json"
merge_json "${combos_dflt[@]}" >"$work/combos-default.json"
merge_json "${progs[@]}" >"$work/programs.json"
merge_json "${progs_dflt[@]}" >"$work/programs-default.json"
"$benchcmp" combos-ratchet -update -counts "$work/combos.json" -baseline "$new/combos-baseline.json" >/dev/null
"$benchcmp" combos-ratchet -update -default-flags -counts "$work/combos-default.json" -baseline "$new/combos-baseline.json" >/dev/null
"$benchcmp" programs-ratchet -update -counts "$work/programs.json" -baseline "$new/programs-baseline.json" >/dev/null
"$benchcmp" programs-ratchet -update -default-flags -counts "$work/programs-default.json" -baseline "$new/programs-baseline.json" >/dev/null
need "$dl_dir/bench-std/std.json"
"$benchcmp" std-ratchet -update -counts "$dl_dir/bench-std/std.json" -baseline "$new/std-baseline.json" >/dev/null

# the baselines of the base: what CI compares with (bench_ratchet_base of scripts/ci/lib.sh); a file the base does not have is not checked, as there
base_dir=${FROM_CI_BASE_DIR:-}
if [ -z "$base_dir" ]; then
  base_dir=$work/base
  mkdir -p "$base_dir"
  base_sha=${BASE_SHA:-$(git merge-base HEAD origin/main 2>/dev/null || true)}
  [ -n "$base_sha" ] || die "no base commit: git fetch origin, or set BASE_SHA"
  for f in "${files[@]}"; do git show "$base_sha:scripts/bench/$f" >"$base_dir/$f" 2>/dev/null || rm -f "$base_dir/$f"; done
fi

# clean: the text without its control characters (newline and tab stay)
clean() { LC_ALL=C tr -d '\000-\010\013-\037\177'; }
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
check ratchet baseline.json
check ratchet baseline-default.json
check calls-ratchet calls-baseline.json
check combos-ratchet combos-baseline.json
check programs-ratchet programs-baseline.json
check std-ratchet std-baseline.json
if [ "$bad" -ne 0 ]; then
  echo "from-ci: nothing was written; loosen.json was not touched" >&2
  exit 1
fi

# every number of a baseline, one per line: <path>\t<value>
# The artifacts are input from outside: a name in them (a program, a context) can hold a control character, so every control character becomes "?" here (the tab
# too, which separates the fields) and what benchcmp prints is cleaned the same way (clean) before it reaches the terminal.
flat() { jq -r 'def safe: tostring | gsub("[\u0000-\u001f\u007f]"; "?"); [paths(scalars) as $p | [($p | map(safe) | join("/")), (getpath($p) | safe)] | join("\t")] | .[]' "$1" | sort; }
changed=0
for f in "${files[@]}"; do
  cmp -s "$baselines/$f" "$new/$f" && continue
  changed=1
  echo "== $f" >&2
  join -t "$(printf '\t')" -a1 -a2 -e '(none)' -o 0,1.2,2.2 <(flat "$baselines/$f") <(flat "$new/$f") |
    awk -F'\t' '$2 != $3 { printf "  %s: %s -> %s\n", $1, $2, $3 }' >&2
  cp "$new/$f" "$baselines/$f"
done
if [ "$changed" -eq 0 ]; then
  echo "from-ci: the baselines already hold the numbers of the run (nothing changed)" >&2
  exit 0
fi
git diff --stat -- "$baselines" >&2 || true
