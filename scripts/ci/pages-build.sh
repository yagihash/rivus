#!/usr/bin/env bash
# The job pages. Usage: scripts/ci/pages-build.sh <artifact directory of bench-flow> <site directory>
# Turns the output of bench-flow (rows.tsv and summary.md) into the site that GitHub Pages serves. The site directory may already hold the
# history.jsonl of the last published site (the workflow fetches it); nothing else in it is read. It gets no token and writes nothing outside
# the site directory. Needs jq.
#
# Files of the site:
#   index.html     the page for people (no JavaScript, no external file): the counts per language, the history, the table of rows with a link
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

# The page.
jq -n -r --argjson cov "$cov" --argjson rows "$rows" --argjson classes "$classes" --rawfile hist "$hist" '
  def esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
  def sha: sub(" .*$"; "");
  def names: {match: "正しく検出", match_caveat: "正しく検出(注意つき)", silent_miss: "サイレントな見逃し", uncertain_miss: "uncertainty つきの見逃し",
              false_positive: "誤検出", uncertain_false_positive: "uncertainty つきの誤検出", control_ok: "検出なし(正常)"};
  def cells($t): "<td>" + ($classes | map($t[.] // 0 | tostring) | join("</td><td>")) + "</td>";
  def link($r): "https://github.com/yagihash/rivus-bench/blob/" + ($cov.rivus_bench | sha) + "/fixtures/" + $r.lang + "/" + $r.fixture + "/" + ($r.source | split(":")[0]) + "#L" + ($r.source | split(":")[1]);
  ($hist | split("\n") | map(select(length > 0) | fromjson)) as $h |
  "<!doctype html>\n<html lang=\"ja\"><head><meta charset=\"utf-8\"><title>rivus: the flow of values</title>\n<style>body{font-family:sans-serif;margin:2em}table{border-collapse:collapse;margin:1em 0}th,td{border:1px solid #888;padding:.2em .5em;text-align:right}td.l,th.l{text-align:left}code{font-size:90%}</style></head><body>",
  "<h1>rivus: the flow of values</h1>",
  "<p>rivus: <code>" + ($cov.rivus | esc) + "</code><br>rivus-bench: <code>" + ($cov.rivus_bench | esc) + "</code><br>機械向け: <a href=\"coverage.json\">coverage.json</a>, <a href=\"history.jsonl\">history.jsonl</a></p>",
  "<h2>言語ごとの集計</h2>",
  "<table><tr><th class=\"l\">言語</th><th class=\"l\">kind</th>" + ($classes | map("<th>" + (names[.] | esc) + "</th>") | join("")) + "</tr>",
  ($cov.langs | to_entries[] | . as $l |
     ($l.value.kinds | to_entries[] | "<tr><td class=\"l\">" + ($l.key | esc) + "</td><td class=\"l\">" + (.key | esc) + "</td>" + cells(.value) + "</tr>"),
     "<tr><th class=\"l\">" + ($l.key | esc) + "</th><th class=\"l\">合計</th>" + cells($l.value.total) + "</tr>"),
  "</table>",
  "<h2>推移</h2>",
  "<table><tr><th class=\"l\">rivus</th><th class=\"l\">rivus-bench</th><th class=\"l\">言語</th>" + ($classes | map("<th>" + (names[.] | esc) + "</th>") | join("")) + "</tr>",
  ($h | reverse[] | . as $e | "<tr><td class=\"l\"><code>" + ($e.rivus | sha | .[0:12] | esc) + "</code></td><td class=\"l\"><code>" + ($e.rivus_bench | sha | .[0:12] | esc) + "</code></td><td class=\"l\">" + ($e.langs | keys | join(",") | esc) + "</td>" + cells($e.total) + "</tr>"),
  "</table>",
  "<h2>行ごとの表</h2>",
  "<table><tr><th class=\"l\">言語</th><th class=\"l\">fixture</th><th class=\"l\">id</th><th class=\"l\">func</th><th class=\"l\">source</th><th class=\"l\">sink</th><th class=\"l\">flow</th><th class=\"l\">分類</th></tr>",
  ($rows[] | . as $r | "<tr><td class=\"l\">" + (.lang | esc) + "</td><td class=\"l\">" + (.fixture | esc) + "</td><td class=\"l\"><a href=\"" + (link($r) | esc) + "\">" + (.id | esc) + "</a></td><td class=\"l\">" + (.func | esc) + "</td><td class=\"l\">" + (.source | esc) + "</td><td class=\"l\">" + (.sink | esc) + "</td><td class=\"l\">" + (.flow | esc) + (if .implicit == "true" then " (暗黙)" else "" end) + "</td><td class=\"l\">" + (names[.class] // .class | esc) + "</td></tr>"),
  "</table></body></html>"' > "$site/index.html"
touch "$site/.nojekyll"
need_nonzero "files in latest/" "$(find "$site/latest" -type f | wc -l | tr -d ' ')"
need_nonzero "lines of history.jsonl" "$(wc -l < "$hist" | tr -d ' ')"
