#!/usr/bin/env bash
# The job pages. Usage: scripts/ci/pages-build.sh <artifact directory of bench-flow> <site directory>
# Turns the output of bench-flow (rows.tsv and summary.md, and the calls: calls.tsv, calls.json and calls-summary.md) into the site that GitHub Pages serves. The site directory may already hold the
# history.jsonl of the last published site (the workflow fetches it); nothing else in it is read. It gets no token and writes nothing outside
# the site directory. Needs jq.
#
# Files of the site:
#   index.html     the page for people (no JavaScript, no external file; the style is site.css next to it): the counts per language, the history, the table of rows with a link
#                  to the row in rivus-bench at the pinned commit, and the two commits of the measurement.
#   coverage.json  for scripts: {"schema":1, "rivus":"<sha>", "rivus_bench":"<sha>", "languages":["go",...],
#                  "total":{"<class>":n,...},
#                  "langs":{"<lang>":{"total":{"<class>":n,...},"kinds":{"<kind>":{"<class>":n,...}}}}}
#                  <class> is one of match, match_caveat, silent_miss, uncertain_miss, false_positive, uncertain_false_positive, control_ok, implicit_reported, implicit_not_reported (an implicit flow: the
#                  seven before it do not count it; a line of history.jsonl of before the two have a silent_miss that holds them: a reader does not compare it)
#                  (every class is present, 0 when none). A "(with changes)" after a sha means the work tree was not clean.
#                  "rivus_flags": the flags of rivus analyze that the measurement depends on (read from `rivusFlags` of scripts/benchcmp/run.go, which passes them).
#                  Fields that were added later, with schema still 1 (the rule: a field is only added, the meaning of the others never changes, so a reader of
#                  schema 1 that ignores what it does not know keeps working; a change of a meaning or a removal is schema 2): "line_only" and "approx" at the top
#                  and in every "langs.<lang>": {"<class>":n,...} of the rows that carry the mark (a part of the class, never added to it). line_only: found on its
#                  lines but not at its columns (silent_miss, uncertain_miss, control_ok, implicit_not_reported only). approx: its uncertainty may come only from the guess of the callees
#                  (`x.m` is every method m of the fixture; match_caveat, uncertain_miss, uncertain_false_positive only). Both are null when the rows.tsv has no
#                  such column (an older artifact): unknown, not 0.
#   history.jsonl  a line per commit of rivus, in the order of measurement: {"rivus":..., "rivus_bench":..., "total":{<class>:n}, "langs":{"<lang>":{<class>:n}},
#                  "line_only":{<class>:n}, "approx":{<class>:n}} (the last two as in coverage.json; the lines of older commits do not have them: a reader takes
#                  a missing one as unknown, not 0).
#                  A commit that is already in the file is not added again.
#                  The line of a commit that the scale watch (scripts/ci/bench-scale.sh, in CI; the report is in the artifact) measured has one more field, "scale": {"time", "elapsed_seconds", "ok", "shapes":
#                  [{"name","param","limit","gate":[..],"runs":[{"n","work":{<count>:n},"duration_ms","wall_ms","peak_memory_bytes"}],"ratios":[the gated ones: {"metric","from_n","to_n","ratio","infinite","ok"}]}]};
#                  a line without it was not measured (a push of a pull request is never). coverage.json has the same "scale" (null when not measured). The page has a section of it.
#   "calls" (coverage.json, a field added with schema still 1): the call graph of rivus against the calls of the ground truth (scripts/ci/bench-calls.sh, from calls.json of the artifact):
#                  {"rivus":"<sha>","rivus_bench":"<sha>" (read from calls-summary.md: the commits this measurement of the calls was made at, the same as the two above),
#                  "languages":[...], "total":{<count>:n}, "langs":{"<lang>":{<count>:n}}}. <count> is lines (the lines of the ground truth, the sum of edge, uncertain, silent_miss, implicit_edge,
#                  implicit_uncertain and implicit_no_edge), edge, uncertain, silent_miss, implicit_edge, implicit_uncertain, implicit_no_edge, and extra (an edge that is not in the ground truth: not in lines).
#                  The line of history.jsonl of a commit has "calls": {"rivus","rivus_bench","langs"} (a line from before has none: unknown, not 0). The page has a section of it
#                  (the table of the counts, the implicit columns, the links to latest/calls.tsv, the history).
#   "combos" (coverage.json, a field added with schema still 1): the combos of rivus-bench (combos/<lang>/: the syntax of a row inside a context), from combos.json of the
#                  artifact (benchcmp combos, written by bench-flow.sh): {"rivus_flags", "languages", "no_truth", "flow":{"<lang>":{"rows", "total":{<class>:n},
#                  "contexts":{"<ctx>":{"rows", "classes":{<class>:n}}}}}, "calls":{"<lang>":{"total":{<count>:n}, "contexts":{"<ctx>":{<count>:n}}}}, "out_of_scope"}
#                  (`go doc ./scripts/benchcmp`). null for an artifact without it. The line of history.jsonl of a commit with it has "combos": {"flow":{"<lang>":{"rows",
#                  "total":{<class>:n}}}, "calls":{"<lang>":{<count>:n}}} (the totals per language, without the contexts; a line without it was measured before: unknown, not 0).
#                  The page has a section of it (scripts/ci/pages/combos.jq: the tables per language and context, and the history), none for an artifact without it.
#   "combos_default" (coverage.json, a field added with schema still 1): the same of default/combos.json (bench-flow-default.sh: the flow rows of type string, measured
#                  without -numeric-taint and without the calls): {"rivus_flags", "languages", "flow", "out_of_scope"}. null for an artifact without it. It is a table of the
#                  section of the combos (the languages with rows of type string only); it is not in history.jsonl.
#   "programs" (coverage.json, a field added with schema still 1): the programs of rivus-bench (programs/<lang>/<name>: layers stacked, several sources and sinks in one program),
#                  from programs/programs.json of the artifact (benchcmp programs; scripts/ci/bench-programs-measure.sh, put together by pages-merge.sh): {"rivus_flags", "languages",
#                  "no_truth", "flow":{"<lang>":{"programs":{"<name>":{"rows","classes","reasons"}},"total":{...}}}, "calls":{"<lang>":{"programs":{"<name>":{<count>:n}},"total":{<count>:n}}},
#                  "out_of_scope"} (`go doc ./scripts/benchcmp`). null for an artifact without it. "programs_default": the same of programs/default/programs.json (the rows of type string, the
#                  default flags, no calls): {"rivus_flags", "languages", "flow", "out_of_scope"}. Neither is in history.jsonl. The page has a section of it (scripts/ci/pages/programs.jq).
#   "std" (coverage.json, a field added with schema still 1): the std functions of rivus-bench (stdlib/<lang>/<kind>: one call of one std function), from std/std.json of the artifact
#                  (benchcmp std; scripts/ci/bench-std-measure.sh): {"rivus_flags", "languages", "no_truth", "flow":{"<lang>":{"kinds":{"<kind>":{"total":{"rows","classes"},
#                  "carries":{"<carry>":{...}}}},"total":{...}}}} (`go doc ./scripts/benchcmp`). null for an artifact without it. Not in history.jsonl. The page has a section of it (scripts/ci/pages/std.jq).
#   "axes" (coverage.json, a field added with schema still 1): the axes of rivus-bench (axes/<lang>/<axis>--<variant>: a flow and its control that differ in one thing, in some variants two controls), from axes/axes.json
#                  of the artifact (benchcmp axes; scripts/ci/bench-axes-measure.sh): {"rivus_flags", "languages", "no_truth", "axes":{"<lang>":{"<axis>":{"pairs","distinguished","classes"}}},
#                  "fixtures":{"<lang>":{"<axis>--<variant>":{...}}}} (`go doc ./scripts/benchcmp`). null for an artifact without it. Not in history.jsonl. The page has a section of it (scripts/ci/pages/axes.jq).
#   "codegen" (coverage.json, a field added with schema still 1): the codegen set of rivus-bench (codegen/<lang>/<shape>--<mechanism>: a value through generated code or a macro, a flow and its
#                  control that differ in one thing), from codegen/codegen.json of the artifact (benchcmp codegen; scripts/ci/bench-codegen-measure.sh): {"rivus_flags", "languages", "no_truth",
#                  "flow", "calls":{"<lang>":{"programs","total"}}, "shapes":{"<lang>":{"<shape>":{"pairs","distinguished","classes"}}}, "fixtures":{"<lang>":{"<shape>--<mechanism>":{...}}}}
#                  (`go doc ./scripts/benchcmp`). null for an artifact without it. Not in history.jsonl. The page has a section of it (scripts/ci/pages/codegen.jq).
#   latest/        the files of the artifact (rows.tsv, summary.md, calls.tsv, and the directories scale, programs, axes, codegen, std) as they are; the page links to them (calls.tsv is only linked, not read).
source "$(dirname "$0")/lib.sh"
art=${1:?usage: pages-build.sh <artifact directory> <site directory>}
site=${2:?usage: pages-build.sh <artifact directory> <site directory>}
[ -d "$art" ] || die "the artifact directory '$art' does not exist"
[ -s "$art/rows.tsv" ] || die "$art/rows.tsv is missing or empty"
[ -s "$art/summary.md" ] || die "$art/summary.md is missing or empty"
command -v jq >/dev/null || die "jq is needed"

rivus_sha=$(sed -n '/^- rivus: /{s///p;q;}' "$art/summary.md")
bench_sha=$(sed -n '/^- rivus-bench: /{s///p;q;}' "$art/summary.md")
[ -n "$rivus_sha" ] && [ -n "$bench_sha" ] || die "summary.md has no '- rivus:' or '- rivus-bench:' line"

# The calls (bench-calls.sh): the counts, and the two commits of that measurement, which must be those of the flow (one job measured both).
for f in calls.tsv calls.json calls-summary.md; do [ -s "$art/$f" ] || die "$art/$f is missing or empty"; done
calls_rivus=$(sed -n '/^- rivus: /{s///p;q;}' "$art/calls-summary.md")
calls_bench=$(sed -n '/^- rivus-bench: /{s///p;q;}' "$art/calls-summary.md")
[ -n "$calls_rivus" ] && [ -n "$calls_bench" ] || die "calls-summary.md has no '- rivus:' or '- rivus-bench:' line"
[ "$calls_rivus" = "$rivus_sha" ] && [ "$calls_bench" = "$bench_sha" ] || die "the calls were measured at another commit (rivus $calls_rivus, rivus-bench $calls_bench) than the flow ($rivus_sha, $bench_sha): a tracked file changed between the measurement of the flow and the one of the calls (the commit has \"(with changes)\" after it), or the two were not measured in one job"
tmp=$(mktemp -d "$TMP_DIR/pages-build.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
jq -c --arg rivus "$calls_rivus" --arg bench "$calls_bench" '
  if (type == "object" and length > 0 and all(.[]; type == "object" and (.lines | type) == "number" and .lines > 0)) | not then error("calls.json has no language with lines") else . end
  | {rivus: $rivus, rivus_bench: $bench, languages: (keys | sort), langs: .,
     total: (reduce .[] as $l ({}; reduce ($l | to_entries[]) as $e (.; .[$e.key] = ((.[$e.key] // 0) + $e.value))))}' "$art/calls.json" > "$tmp/calls.json" || die "calls.json cannot be read"

# The flags of rivus analyze of the measurement: the one place is `var rivusFlags` of scripts/benchcmp/run.go.
rivus_flags=$(sed -n '/^var rivusFlags = \[\]string{.*}$/{s/^var rivusFlags = \[\]string{\(.*\)}$/[\1]/p;q;}' scripts/benchcmp/run.go)
jq -e 'type == "array" and length > 0 and all(type == "string")' <<<"$rivus_flags" >/dev/null 2>&1 || die "rivusFlags is not in scripts/benchcmp/run.go"

# The scale watch is not run here (it needs the extractors of Dart and Rust): CI measured it per language (scripts/ci/bench-scale.sh), and pages-merge.sh put the reports
# together in $art/scale; it goes into latest/ with the rest. An artifact without it (a run by hand) has none. A gate that failed does not stop the build: the page and the
# history of this commit are written and published first (the page says "gate: failed"), and then this script fails.
# $PAGES_REQUIRE_SCALE=1 (pages.yml sets it) makes a missing report an error; an artifact handed in by hand does not need one.
scale_failed=0
if [ "${PAGES_REQUIRE_SCALE:-}" = 1 ] && [ ! -s "$art/scale/scale.json" ]; then
  die "PAGES_REQUIRE_SCALE=1 and $art/scale/scale.json is missing or empty: CI measured no scale watch for this commit"
fi
if [ -s "$art/scale/scale.json" ]; then
  [ "$(jq '.ok' "$art/scale/scale.json")" = true ] || scale_failed=1
  if [ "$scale_failed" -eq 1 ]; then
    [ "$(jq '.ok == false and (.shapes | length) > 0' "$art/scale/scale.json")" = true ] || die "the scale report says it failed and has no shapes"
  fi
fi

mkdir -p "$site/latest"
cp -R "$art"/. "$site/latest"/

# The rows as JSON (the table has a header line; a tab or a newline never occurs inside a value, benchcmp keeps them out).
# The rows are big (a row per case), so they never go on a command line (ARG_MAX): a file, read with --slurpfile.
jq -R -s '
  split("\n") | map(select(length > 0) | split("\t")) | .[1:]
  | map({lang: .[0], fixture: .[1], kind: .[2], id: .[3], func: .[4], source: .[5], sink: .[6], flow: .[7], implicit: .[8], class: .[9], line_only: .[10], approx: .[11]})' "$site/latest/rows.tsv" > "$tmp/rows.json"
need_nonzero "rows" "$(jq length "$tmp/rows.json")"

classes='["match","match_caveat","silent_miss","uncertain_miss","false_positive","uncertain_false_positive","control_ok","implicit_reported","implicit_not_reported"]'
# Every JSON that can grow (cov, scale, calls, default_flags) goes through a file in $tmp, never an argument or a here-string (ARG_MAX, and a single argument is 128 KiB on Linux).
jq -n --slurpfile rows_a "$tmp/rows.json" --argjson classes "$classes" --arg rivus "$rivus_sha" --arg bench "$bench_sha" --argjson flags "$rivus_flags" '
  $rows_a[0] as $rows |
  def tally: . as $rs | reduce $classes[] as $c ({}; .[$c] = ($rs | map(select(.class == $c)) | length));
  def marked($f): if any(.[]; .[$f] != null) then (. as $rs | reduce $classes[] as $c ({}; .[$c] = ($rs | map(select(.class == $c and .[$f] == "true")) | length))) else null end;
  { schema: 1, rivus: $rivus, rivus_bench: $bench,
    rivus_flags: $flags,
    languages: ($rows | map(.lang) | unique),
    total: ($rows | tally), line_only: ($rows | marked("line_only")), approx: ($rows | marked("approx")),
    langs: ($rows | group_by(.lang) | map({key: .[0].lang, value: {total: tally, line_only: marked("line_only"), approx: marked("approx"), kinds: (group_by(.kind) | map({key: .[0].kind, value: tally}) | from_entries)}}) | from_entries) }' > "$tmp/cov0.json"
# The flow of values with the default flags (bench-flow.sh: $art/default/rows.tsv, only the rows of type string): the counts, with the flags (those of the measurement above without -numeric-taint).
# The columns of the class and of the language are read by their place (the first columns of rows.tsv do not move). An artifact without it (from before) has null.
echo null > "$tmp/default_flags.json"
if [ -s "$art/default/rows.tsv" ]; then
  jq -R -s -c --argjson classes "$classes" --argjson flags "$rivus_flags" '
    split("\n") | map(select(length > 0) | split("\t")) | .[1:] | map({lang: .[0], class: .[9]}) as $rows
    | if ($rows | length) == 0 then error("default/rows.tsv has no rows") else . end
    | def tally: . as $rs | reduce $classes[] as $c ({}; .[$c] = ($rs | map(select(.class == $c)) | length));
      {rivus_flags: ($flags | map(select(. != "-numeric-taint"))), total: ($rows | tally), langs: ($rows | group_by(.lang) | map({key: .[0].lang, value: {total: tally}}) | from_entries)}' "$art/default/rows.tsv" > "$tmp/default_flags.json" || die "default/rows.tsv cannot be read"
fi
# The scale watch of this run, as it goes into the history: the counts of work, the times and the memory of every size, and the ratios that are gated.
echo null > "$tmp/scale.json"
if [ -s "$art/scale/scale.json" ]; then
  jq -c '{time, elapsed_seconds, ok, shapes: [.shapes[] | {name, param, limit: .max_ratio, gate} + (if .lang != null then {lang} else {} end) + {runs: [.runs[] | {n, work, duration_ms, wall_ms, peak_memory_bytes} + (if .index_ms != null then {index_ms, graph_callers_ms, graph_path_ms} else {} end) + (if .extractor_ms != null then {extractor_ms, read_ms} else {} end)],
    ratios: [.ratios[] | select(.gated) | {metric, from_n: .from_n, to_n: .to_n, ratio, limit, infinite: (.infinite // false), ok}]}]}' "$art/scale/scale.json" > "$tmp/scale.json"
  need_nonzero "shapes of the scale watch" "$(jq '.shapes | length' "$tmp/scale.json")"
fi
# The combos (benchcmp combos: $art/combos.json): the counts per language and context, as they are. An artifact without it (from before) has null.
echo null > "$tmp/combos.json"
if [ -s "$art/combos.json" ]; then
  jq -c 'if (type == "object" and (.flow | type) == "object") | not then error("combos.json has no flow") else {rivus_flags, languages, no_truth, flow, calls, out_of_scope} end' "$art/combos.json" > "$tmp/combos.json" || die "combos.json cannot be read"
fi
# The combos measured with the default flags (bench-flow-default.sh: $art/default/combos.json, the flow rows of type string, no calls). null without it.
echo null > "$tmp/combos_default.json"
if [ -s "$art/default/combos.json" ]; then
  jq -c 'if (type == "object" and (.flow | type) == "object") | not then error("default/combos.json has no flow") else {rivus_flags, languages, flow, out_of_scope} end' "$art/default/combos.json" > "$tmp/combos_default.json" || die "default/combos.json cannot be read"
fi
# The programs (benchcmp programs: $art/programs/programs.json, and the default flags: $art/programs/default/programs.json): the counts per language and program, as they are. null without them.
echo null > "$tmp/programs.json"
if [ -s "$art/programs/programs.json" ]; then
  jq -c 'if (type == "object" and (.flow | type) == "object") | not then error("programs/programs.json has no flow") else {rivus_flags, languages, no_truth, flow, calls, out_of_scope} end' "$art/programs/programs.json" > "$tmp/programs.json" || die "programs/programs.json cannot be read"
fi
echo null > "$tmp/programs_default.json"
if [ -s "$art/programs/default/programs.json" ]; then
  jq -c 'if (type == "object" and (.flow | type) == "object") | not then error("programs/default/programs.json has no flow") else {rivus_flags, languages, flow, out_of_scope} end' "$art/programs/default/programs.json" > "$tmp/programs_default.json" || die "programs/default/programs.json cannot be read"
fi
# The std functions (benchcmp std: $art/std/std.json): the counts per language, kind and carry, as they are. null without it.
echo null > "$tmp/std.json"
if [ -s "$art/std/std.json" ]; then
  jq -c 'if (type == "object" and (.flow | type) == "object") | not then error("std/std.json has no flow") else {rivus_flags, languages, no_truth, flow} end' "$art/std/std.json" > "$tmp/std.json" || die "std/std.json cannot be read"
fi
# The axes (benchcmp axes: $art/axes/axes.json): the counts per language, axis and fixture, as they are. null without it.
echo null > "$tmp/axes.json"
if [ -s "$art/axes/axes.json" ]; then
  jq -c 'if (type == "object" and (.axes | type) == "object" and (.fixtures | type) == "object") | not then error("axes/axes.json has no axes") else {rivus_flags, languages, no_truth, axes, fixtures} end' "$art/axes/axes.json" > "$tmp/axes.json" || die "axes/axes.json cannot be read"
fi
# The codegen set (benchcmp codegen: $art/codegen/codegen.json): the counts per language, shape and fixture, as they are. null without it.
echo null > "$tmp/codegen.json"
if [ -s "$art/codegen/codegen.json" ]; then
  jq -c 'if (type == "object" and (.shapes | type) == "object" and (.fixtures | type) == "object" and (.calls | type) == "object" and (.flow | type) == "object") | not then error("codegen/codegen.json has no shapes, fixtures, calls or flow") else {rivus_flags, languages, no_truth, flow, calls, shapes, fixtures} end' "$art/codegen/codegen.json" > "$tmp/codegen.json" || die "codegen/codegen.json cannot be read"
fi
jq --slurpfile codegen "$tmp/codegen.json" --slurpfile axes "$tmp/axes.json" --slurpfile std "$tmp/std.json" --slurpfile scale "$tmp/scale.json" --slurpfile calls "$tmp/calls.json" --slurpfile default_flags "$tmp/default_flags.json" --slurpfile combos "$tmp/combos.json" --slurpfile combos_default "$tmp/combos_default.json" --slurpfile programs "$tmp/programs.json" --slurpfile programs_default "$tmp/programs_default.json" '. + {scale: $scale[0], calls: $calls[0], default_flags: $default_flags[0], combos: $combos[0], combos_default: $combos_default[0], programs: $programs[0], programs_default: $programs_default[0], axes: $axes[0], codegen: $codegen[0], std: $std[0]}' "$tmp/cov0.json" > "$tmp/cov.json"
jq -S . "$tmp/cov.json" > "$site/coverage.json"

# History: append this commit unless it is there already. No history is an empty start.
hist=$site/history.jsonl
[ -f "$hist" ] || : > "$hist"
line=$(jq -c '{rivus, rivus_bench, total, langs: (.langs | map_values(.total)), line_only, approx} + {calls: {rivus: .calls.rivus, rivus_bench: .calls.rivus_bench, langs: .calls.langs}} + (if .scale != null then {scale} else {} end) + (if .combos != null then {combos: {flow: (.combos.flow | map_values({rows, total})), calls: ((.combos.calls // {}) | map_values(.total))}} else {} end)' "$tmp/cov.json")
if [ -n "$(jq -c --arg r "$rivus_sha" 'select(.rivus == $r)' "$hist")" ]; then
  log "history.jsonl already has $rivus_sha"
else
  echo "$line" >> "$hist"
fi

# The page: the program is scripts/ci/pages/index.jq, the style is scripts/ci/pages/site.css (copied to the site).
pages_dir=$(dirname "$0")/pages
cp "$pages_dir/site.css" "$site/site.css"
jq -n -r --slurpfile cov_a "$tmp/cov.json" --slurpfile rows "$tmp/rows.json" --argjson classes "$classes" --rawfile hist "$hist" -L "$pages_dir" -f "$pages_dir/index.jq" > "$site/index.html"
touch "$site/.nojekyll"
need_nonzero "files in latest/" "$(find "$site/latest" -type f | wc -l | tr -d ' ')"
need_nonzero "lines of history.jsonl" "$(wc -l < "$hist" | tr -d ' ')"
# A failed gate: the site is complete here. With $PAGES_GATE_FAILED_FILE set (pages.yml sets it), this script only writes that file and succeeds, so that the workflow publishes
# the site and fails afterwards (a step that fails would stop the upload and the deploy). Without it, this script fails itself.
if [ "$scale_failed" -eq 1 ]; then
  if [ -n "${PAGES_GATE_FAILED_FILE:-}" ]; then
    echo "the gate of scale failed" > "$PAGES_GATE_FAILED_FILE"
    log "the gate of scale failed: the site is built with it; $PAGES_GATE_FAILED_FILE says so, and the workflow fails after the deploy"
  else
    die "the gate of scale failed: the page and the history are built with it (see gate: failed in the section of the scale)"
  fi
fi
