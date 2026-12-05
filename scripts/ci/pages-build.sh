#!/usr/bin/env bash
# The job pages. Usage: scripts/ci/pages-build.sh <artifact directory of bench-flow> <site directory>
# Turns the output of bench-flow (rows.tsv and summary.md) into the site that GitHub Pages serves. The site directory may already hold the
# history.jsonl of the last published site (the workflow fetches it); nothing else in it is read. It gets no token and writes nothing outside
# the site directory. Needs jq.
#
# Files of the site:
#   index.html     the page for people (no JavaScript, no external file; the style is site.css next to it): the counts per language, the history, the table of rows with a link
#                  to the row in rivus-bench at the pinned commit, and the two commits of the measurement.
#   coverage.json  for scripts: {"schema":1, "rivus":"<sha>", "rivus_bench":"<sha>", "languages":["go",...],
#                  "total":{"<class>":n,...},
#                  "langs":{"<lang>":{"total":{"<class>":n,...},"kinds":{"<kind>":{"<class>":n,...}}}}}
#                  <class> is one of match, match_caveat, silent_miss, uncertain_miss, false_positive, uncertain_false_positive, control_ok
#                  (every class is present, 0 when none). A "(with changes)" after a sha means the work tree was not clean.
#   history.jsonl  a line per commit of rivus, in the order of measurement: {"rivus":..., "rivus_bench":..., "total":{<class>:n}, "langs":{"<lang>":{<class>:n}}}.
#                  A commit that is already in the file is not added again.
#   latest/        the files of the artifact (rows.tsv, summary.md) as they are.
source "$(dirname "$0")/lib.sh"
art=${1:?usage: pages-build.sh <artifact directory> <site directory>}
site=${2:?usage: pages-build.sh <artifact directory> <site directory>}
[ -d "$art" ] || die "the artifact directory '$art' does not exist"
[ -s "$art/rows.tsv" ] || die "$art/rows.tsv is missing or empty"
[ -s "$art/summary.md" ] || die "$art/summary.md is missing or empty"
command -v jq >/dev/null || die "jq is needed"

rivus_sha=$(sed -n 's/^- rivus: //p' "$art/summary.md" | head -1)
bench_sha=$(sed -n 's/^- rivus-bench: //p' "$art/summary.md" | head -1)
[ -n "$rivus_sha" ] && [ -n "$bench_sha" ] || die "summary.md has no '- rivus:' or '- rivus-bench:' line"

mkdir -p "$site/latest"
cp -R "$art"/. "$site/latest"/

# The rows as JSON (the table has a header line; a tab or a newline never occurs inside a value, benchcmp keeps them out).
rows=$(jq -R -s '
  split("\n") | map(select(length > 0) | split("\t")) | .[1:]
  | map({lang: .[0], fixture: .[1], kind: .[2], id: .[3], func: .[4], source: .[5], sink: .[6], flow: .[7], implicit: .[8], class: .[9]})' "$site/latest/rows.tsv")
need_nonzero "rows" "$(jq length <<<"$rows")"

classes='["match","match_caveat","silent_miss","uncertain_miss","false_positive","uncertain_false_positive","control_ok"]'
cov=$(jq -n --argjson rows "$rows" --argjson classes "$classes" --arg rivus "$rivus_sha" --arg bench "$bench_sha" '
  def tally: . as $rs | reduce $classes[] as $c ({}; .[$c] = ($rs | map(select(.class == $c)) | length));
  { schema: 1, rivus: $rivus, rivus_bench: $bench,
    languages: ($rows | map(.lang) | unique),
    total: ($rows | tally),
    langs: ($rows | group_by(.lang) | map({key: .[0].lang, value: {total: tally, kinds: (group_by(.kind) | map({key: .[0].kind, value: tally}) | from_entries)}}) | from_entries) }')
jq -S . <<<"$cov" > "$site/coverage.json"

# History: append this commit unless it is there already. No history is an empty start.
hist=$site/history.jsonl
[ -f "$hist" ] || : > "$hist"
line=$(jq -c '{rivus, rivus_bench, total, langs: (.langs | map_values(.total))}' <<<"$cov")
if [ -n "$(jq -c --arg r "$rivus_sha" 'select(.rivus == $r)' "$hist")" ]; then
  log "history.jsonl already has $rivus_sha"
else
  echo "$line" >> "$hist"
fi

# The page: the program is scripts/ci/pages/index.jq, the style is scripts/ci/pages/site.css (copied to the site).
pages_dir=$(dirname "$0")/pages
cp "$pages_dir/site.css" "$site/site.css"
jq -n -r --argjson cov "$cov" --argjson rows "$rows" --argjson classes "$classes" --rawfile hist "$hist" -f "$pages_dir/index.jq" > "$site/index.html"
touch "$site/.nojekyll"
need_nonzero "files in latest/" "$(find "$site/latest" -type f | wc -l | tr -d ' ')"
need_nonzero "lines of history.jsonl" "$(wc -l < "$hist" | tr -d ' ')"
