#!/usr/bin/env bash
# Usage: scripts/ci/pages-merge.sh <downloaded artifacts directory> <output directory> <language>...
# pages.yml builds the site from the artifacts of the CI run of the commit (ci.yml uploads them on a push to main), not from a measurement of its own. CI measures a
# language in a job each; this puts the per-language artifacts back into the one directory that pages-build.sh reads (what `BENCH_LANGS=<all> bench-flow.sh bench-out`
# and `bench-flow-default.sh bench-out/default` wrote when pages.yml measured everything in one job).
# The artifacts directory has a directory per artifact (actions/download-artifact), named <kind>-<language>:
#   bench-flow-<lang>          rows.tsv summary.md calls.tsv calls.json calls-summary.md          -> <out>/
#   bench-combos-<lang>-<dir>  combos.json combo-rows.tsv combo-calls.tsv summary.md (combos)      -> <out>/ (summary.md: its section of the combos is appended;
#                              <dir> is arg, ret, xmod, async, dyn or nest (combo_dirs), the direction a job measured: all are needed, and they are merged into the one combos.json)
#   bench-flow-default-<lang>-rows    rows.tsv summary.md                                         -> <out>/default/ (the job of the part rows)
#   bench-flow-default-<lang>-combos  combos.json combo-rows.tsv summary.md                       -> <out>/default/ (the job of the part combos; both are needed)
#   bench-programs-<lang>      rows.tsv calls.tsv programs.json summary.md, default/{rows.tsv programs.json summary.md} (scripts/ci/bench-programs-measure.sh) -> <out>/programs/
#   bench-std                  rows.tsv std.json summary.md (scripts/ci/bench-std-measure.sh: the std functions, every language in one artifact) -> <out>/std/
#   bench-scale-<lang>         scale.json scale.md (scripts/ci/bench-scale.sh: the scale watch of the language) -> <out>/scale/ (the shapes of every language in one report)
# The files are data (TSV, JSON, Markdown): nothing in the artifacts is run. A language with a missing artifact or file, a file that is empty, or a commit
# that differs between the artifacts (the "- rivus:" and "- rivus-bench:" lines of summary.md) fails: a site must not mix two commits.
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/combo-dirs.sh"
in=${1:?usage: pages-merge.sh <artifacts directory> <output directory> <language>...}
out=${2:?usage: pages-merge.sh <artifacts directory> <output directory> <language>...}
shift 2
[ $# -gt 0 ] || die "no language"
command -v jq >/dev/null || die "jq is needed"
# the rows of benchcmp are ordered by language (name), so the merge is too
mapfile -t langs < <(printf '%s\n' "$@" | LC_ALL=C sort -u)

need() { [ -s "$1" ] || die "$1 is missing or empty"; }
# concat <output> <file name> <directory>...: the header of the first, the rows of every one (a file without rows has the header only)
concat() {
  local dest=$1 name=$2 d
  shift 2
  for d in "$@"; do need "$d/$name"; done
  head -n 1 "$1/$name" >"$dest"
  for d in "$@"; do tail -n +2 "$d/$name" >>"$dest"; done
}
# header_sha <summary.md> <label>: the commit a summary says it was measured at
sha_of() { sed -n "s/^- $2: //p" "$1" | head -1; }
# the header of a summary is up to its second blank line (the title and the list of facts); the body is the rest
summary_body() { awk 'b >= 2 { print; next } /^$/ { b++ }' "$1"; }
# merged_summary <output> <title kind> <file>...: the header of the first with all languages, then the body of each
merged_summary() {
  local dest=$1 f first all
  shift
  first=$1
  all=$(IFS=,; echo "${langs[*]}")
  awk -v langs="$all" 'b >= 2 { exit } /^- languages: / { print "- languages: " langs; next } { print } /^$/ { b++ }' "$first" >"$dest"
  for f in "$@"; do summary_body "$f" >>"$dest"; done
}
check_sha() {
  local f=$1 label=$2 want=$3
  [ "$(sha_of "$f" "$label")" = "$want" ] || die "$f was measured at another commit ($label: $(sha_of "$f" "$label")) than the others ($want)"
}

rm -rf "$out"
mkdir -p "$out/default"
flow=() combos=() dflt=() dflt_rows=() dflt_combos=() scale=() progs=()
for l in "${langs[@]}"; do
  flow+=("$in/bench-flow-$l") dflt_rows+=("$in/bench-flow-default-$l-rows") dflt_combos+=("$in/bench-flow-default-$l-combos") scale+=("$in/bench-scale-$l") progs+=("$in/bench-programs-$l")
  for d in $(combo_dirs "$l"); do combos+=("$in/bench-combos-$l-$d"); done
done

# a language's default-flag summary is its rows part then its combos part
for i in "${!dflt_rows[@]}"; do dflt+=("${dflt_rows[$i]}" "${dflt_combos[$i]}"); done
for d in "${flow[@]}"; do need "$d/summary.md"; done
rivus=$(sha_of "${flow[0]}/summary.md" rivus)
bench=$(sha_of "${flow[0]}/summary.md" rivus-bench)
[ -n "$rivus" ] && [ -n "$bench" ] || die "${flow[0]}/summary.md has no '- rivus:' or '- rivus-bench:' line"
std=$in/bench-std
for d in "${flow[@]}" "${combos[@]}" "${dflt[@]}" "${progs[@]}" "$std"; do
  need "$d/summary.md"
  check_sha "$d/summary.md" rivus "$rivus"
  check_sha "$d/summary.md" rivus-bench "$bench"
done
for d in "${flow[@]}"; do
  need "$d/calls-summary.md"
  check_sha "$d/calls-summary.md" rivus "$rivus"
  check_sha "$d/calls-summary.md" rivus-bench "$bench"
done

# the flow of values (numeric flags) and the calls
concat "$out/rows.tsv" rows.tsv "${flow[@]}"
concat "$out/calls.tsv" calls.tsv "${flow[@]}"
for d in "${flow[@]}"; do need "$d/calls.json"; done
jq -s 'add' "${flow[@]/%//calls.json}" >"$out/calls.json"
merged_summary "$out/calls-summary.md" "${flow[@]/%//calls-summary.md}"
merged_summary "$out/summary.md" "${flow[@]/%//summary.md}"
# the combos: the section of each (summary.md of bench-combos has the header, then the section of the combos)
concat "$out/combo-rows.tsv" combo-rows.tsv "${combos[@]}"
concat "$out/combo-calls.tsv" combo-calls.tsv "${combos[@]}"
combo_json() {
  jq -s 'def u($k): [.[][$k] // []] | add | unique;
    {rivus_flags: .[0].rivus_flags, languages: u("languages"), no_truth: u("no_truth"),
     flow: (map(.flow // {}) | add), calls: ([.[].calls // empty] | if length > 0 then add else null end), out_of_scope: (map(.out_of_scope // {}) | add)}' "$@"
}
for d in "${combos[@]}"; do need "$d/combos.json"; done
combo_json "${combos[@]/%//combos.json}" >"$out/combos.json"
# one section for all the combos, not one per job: the jobs of the three directions each print the whole section (title, text, tables), so the title, the text and the
# heads of the tables come from the first and every job adds its notes (the "- <lang>(<dir>): ..." lines) and its rows of each table (languages in order, arg before ret before xmod before async before dyn before nest)
# combo_rest <summary.md> <job>: the sections after the combos' own (the ratchet of the job), kept whole for every job; the job (language and direction) is added to each
# heading, because the sections of the jobs sit one after another and say the same title
combo_rest() { summary_body "$1" | awk -v job="$2" '/^## / && !/^## 組み合わせ/ { r = 1 } r && /^## / { $0 = $0 " — " job } r'; }
combo_part() { # <part> <summary.md>: part = intro (up to the flags line), notes, flowhead, flowrows, callshead, callsrows, callsnote
  summary_body "$2" | awk -v part="$1" '
    /^## / { sec = "" }
    /^## / && !/^## 組み合わせ/ { past = 1 }
    /^### 値の流れ/ { sec = "flow"; head = 1 }
    /^### 呼び出し/ { sec = "calls"; head = 1 }
    sec == "" && part == "intro" { print }
    sec == "" && part == "notes" && !past && /^- / && !/^- フラグ/ { print }
    sec != "" && head && part == sec "head" { print }
    sec != "" && !head && /^\|/ && part == sec "rows" { print }
    sec == "calls" && /^- 呼び出しの欄/ && part == "callsnote" { print }
    /^\| --- / { head = 0 }'
}
if [ "${#combos[@]}" -gt 0 ]; then
  first=${combos[0]}/summary.md
  # the intro ends with the flags line; the first job's notes come after it, so the intro is cut there
  combo_part intro "$first" | awk '{ print } /^- フラグ/ { exit }' >>"$out/summary.md"
  for d in "${combos[@]}"; do combo_part notes "$d/summary.md"; done | awk '!seen[$0]++' >>"$out/summary.md"
  echo >>"$out/summary.md"
  combo_part flowhead "$first" >>"$out/summary.md"
  for d in "${combos[@]}"; do combo_part flowrows "$d/summary.md"; done >>"$out/summary.md"
  if [ -n "$(combo_part callshead "$first")" ]; then
    echo >>"$out/summary.md"
    combo_part callshead "$first" >>"$out/summary.md"
    for d in "${combos[@]}"; do combo_part callsrows "$d/summary.md"; done >>"$out/summary.md"
    echo >>"$out/summary.md"
    combo_part callsnote "$first" >>"$out/summary.md"
  fi
  for d in "${combos[@]}"; do echo >>"$out/summary.md"; combo_rest "$d/summary.md" "$(basename "$d" | sed 's/^bench-combos-//; s/-/ /g')" >>"$out/summary.md"; done
fi
# the flow of values with the default flags
concat "$out/default/rows.tsv" rows.tsv "${dflt_rows[@]}"
concat "$out/default/combo-rows.tsv" combo-rows.tsv "${dflt_combos[@]}"
for d in "${dflt_combos[@]}"; do need "$d/combos.json"; done
combo_json "${dflt_combos[@]/%//combos.json}" >"$out/default/combos.json"
merged_summary "$out/default/summary.md" "${dflt[@]/%//summary.md}"
# the programs (benchcmp programs, one job a language): the rows and the counts of every language, and those of the default flags
mkdir -p "$out/programs/default"
concat "$out/programs/rows.tsv" rows.tsv "${progs[@]}"
concat "$out/programs/calls.tsv" calls.tsv "${progs[@]}"
concat "$out/programs/default/rows.tsv" rows.tsv "${progs[@]/%//default}"
programs_json() {
  jq -s 'def u($k): [.[][$k] // []] | add | unique;
    {rivus_flags: .[0].rivus_flags, languages: u("languages"), no_truth: u("no_truth"),
     flow: (map(.flow // {}) | add), calls: ([.[].calls // empty] | if length > 0 then add else null end), out_of_scope: (map(.out_of_scope // {}) | add)}' "$@"
}
for d in "${progs[@]}"; do need "$d/programs.json"; need "$d/default/programs.json"; need "$d/default/summary.md"; done
programs_json "${progs[@]/%//programs.json}" >"$out/programs/programs.json"
programs_json "${progs[@]/%//default/programs.json}" >"$out/programs/default/programs.json"
merged_summary "$out/programs/summary.md" "${progs[@]/%//summary.md}"
merged_summary "$out/programs/default/summary.md" "${progs[@]/%//default/summary.md}"
# the std functions (benchcmp std, one job for every language): as they are
mkdir -p "$out/std"
need "$std/rows.tsv"; need "$std/std.json"
cp "$std/rows.tsv" "$std/std.json" "$std/summary.md" "$out/std/"
# the scale watch: one report with the shapes of every language (ok only when every one is; "time" is the first language's (the field the page and history.jsonl read), "times" is the time of each language ({go, dart, rust}: the jobs measure at their own moment); the seconds are the sum of the jobs)
mkdir -p "$out/scale"
for d in "${scale[@]}"; do need "$d/scale.json"; need "$d/scale.md"; done
jq -s --arg langs "${langs[*]}" '($langs | split(" ")) as $l | {schema: .[0].schema, time: .[0].time, times: ([range(length) as $i | {key: $l[$i], value: .[$i].time}] | from_entries), go_version: .[0].go_version, workers: .[0].workers, ok: (all(.[]; .ok)), failures: (map(.failures // []) | add),
  shapes: (map(.shapes) | add), elapsed_seconds: (map(.elapsed_seconds // 0) | add)}' "${scale[@]/%//scale.json}" >"$out/scale/scale.json"
need_nonzero "shapes of the scale watch" "$(jq '.shapes | length' "$out/scale/scale.json")"
cat "${scale[@]/%//scale.md}" >"$out/scale/scale.md"
log "pages-merge: ${langs[*]} at rivus $rivus, rivus-bench $bench -> $out"
