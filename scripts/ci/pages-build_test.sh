#!/usr/bin/env bash
# Checks scripts/ci/pages-build.sh on a sample of the output of bench-flow: the same commit twice (one line of history), another commit (two),
# no history (starts empty), and an empty artifact (fails). Usage: scripts/ci/pages-build_test.sh
source "$(dirname "$0")/lib.sh"
# pages-build.sh does not run the scale watch: it reads the report CI measured (scale/scale.json of the artifact, scripts/ci/bench-scale.sh)
t=$(mktemp -d "$TMP_DIR/pages-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mk() { # <dir> <rivus sha>
  mkdir -p "$1"
  printf 'lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox\ngo\tassignstmt--define\tassignstmt\ta1\tf\tmain.go:5:2\tmain.go:6:3\ttrue\tfalse\tmatch\tfalse\tfalse\ngo\tbinaryexpression--plus\tbinaryexpression\tb<1>\tg\tmain.go:9\tmain.go:10\ttrue\tfalse\tsilent_miss\ttrue\tfalse\ngo\tcall\tcall\tc1\th\tmain.go:1\tmain.go:2\tfalse\tfalse\tcontrol_ok\tfalse\tfalse\ndart\tcall\tcall\td1\tk\tmain.dart:3\tmain.dart:4\ttrue\tfalse\tuncertain_miss\tfalse\ttrue\n' > "$1/rows.tsv"
  printf '# rivus\n\n- rivus: %s\n- rivus-bench: 31287a9595db55b5cf791989b62f73924f28d43e\n- languages: go\n' "$2" > "$1/summary.md"
  mkcalls "$1" "$2"
}
# the calls of bench-calls.sh: calls.tsv (not read by pages-build.sh, it is linked), calls.json and calls-summary.md, at the commit <rivus sha>
mkcalls() { # <dir> <rivus sha>
  printf 'lang\tfixture\tsite\tcallee\timplicit\tclass\tdetail\ngo\tf\ta.go:1:1\tb\tfalse\tedge\tvalue\n' > "$1/calls.tsv"
  printf '{\n  "dart": {"lines": 7, "edge": 3, "uncertain": 1, "silent_miss": 1, "implicit_edge": 1, "implicit_no_edge": 1, "extra": 4, "extra_unprobed": 2},\n  "go": {"lines": 10, "edge": 5, "uncertain": 1, "silent_miss": 0, "implicit_edge": 2, "implicit_no_edge": 2, "extra": 1}\n}\n' > "$1/calls.json"
  printf '# rivus: the calls\n\n- rivus: %s\n- rivus-bench: 31287a9595db55b5cf791989b62f73924f28d43e\n- languages: go,dart\n\n| table |\n' "$2" > "$1/calls-summary.md"
}
check() { [ "$2" = "$3" ] || die "$1: got '$2', want '$3'"; }
mk "$t/a1" aaaa; mk "$t/a2" bbbb
scripts/ci/pages-build.sh "$t/a1" "$t/site" >/dev/null 2>&1 || die "first run failed"
scripts/ci/pages-build.sh "$t/a1" "$t/site" >/dev/null 2>&1 || die "rerun failed"
check "lines after the same commit twice" "$(wc -l < "$t/site/history.jsonl" | tr -d ' ')" 1
cp "$t/site/index.html" "$t/index1.html"
scripts/ci/pages-build.sh "$t/a1" "$t/site" >/dev/null 2>&1
cmp -s "$t/index1.html" "$t/site/index.html" || die "the page is not the same for the same input"
scripts/ci/pages-build.sh "$t/a2" "$t/site" >/dev/null 2>&1 || die "second commit failed"
check "lines after another commit" "$(wc -l < "$t/site/history.jsonl" | tr -d ' ')" 2
check "order of history" "$(jq -r .rivus "$t/site/history.jsonl" | paste -sd, -)" "aaaa,bbbb"
check "total match" "$(jq .total.match "$t/site/coverage.json")" 1
check "kind count" "$(jq '.langs.go.kinds.binaryexpression.silent_miss' "$t/site/coverage.json")" 1
check "line_only of silent_miss" "$(jq .line_only.silent_miss "$t/site/coverage.json")" 1
check "line_only per language" "$(jq .langs.go.line_only.silent_miss "$t/site/coverage.json")" 1
check "approx of uncertain_miss" "$(jq .langs.dart.approx.uncertain_miss "$t/site/coverage.json")" 1
check "approx of silent_miss is 0" "$(jq .approx.silent_miss "$t/site/coverage.json")" 0
check "schema" "$(jq .schema "$t/site/coverage.json")" 1
check "line_only in the history" "$(jq -c .line_only.silent_miss "$t/site/history.jsonl" | paste -sd, -)" "1,1"
grep -q 'x.m' "$t/site/index.html" || die "no note on the approximation"
grep -q 'LineOnly' "$t/site/index.html" || die "no LineOnly in the page"
grep -q 'analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint' "$t/site/index.html" || die "not every flag in the notes of the page"
check "rivus_flags" "$(jq -c .rivus_flags "$t/site/coverage.json")" '["-no-builtin-sources-sinks","-no-project-rules","-numeric-taint"]'
# the flags are the ones scripts/benchcmp/run.go passes (the same list, read from it)
check "rivus_flags are those of run.go" "$(jq -r '.rivus_flags | join(" ")' "$t/site/coverage.json")" "$(grep -o '^var rivusFlags = .*' scripts/benchcmp/run.go | grep -o '"-[a-z-]*"' | tr -d '"' | paste -sd' ' -)"
check "bench sha" "$(jq -r .rivus_bench "$t/site/coverage.json")" 31287a9595db55b5cf791989b62f73924f28d43e
grep -q 'rivus-bench/blob/31287a9595db55b5cf791989b62f73924f28d43e/fixtures/go/assignstmt--define/main.go#L5' "$t/site/index.html" || die "no link to the row"
grep -q 'b&lt;1&gt;' "$t/site/index.html" || die "the id is not escaped"
! grep -qi '<script\|http-equiv' "$t/site/index.html" || die "script in the page"
# the contents: one link per h2 of the page, in the same order and with the same text; none for a section left out
check "contents match the headings" "$(grep -o '<li><a href="#[^"]*">[^<]*</a></li>' "$t/site/index.html" | sed 's/<li><a href="#\([^"]*\)">\([^<]*\)<\/a><\/li>/\1 \2/')" "$(grep -o '<h2 id="[^"]*">[^<]*</h2>' "$t/site/index.html" | sed 's/<h2 id="\([^"]*\)">\([^<]*\)<\/h2>/\1 \2/')"
check "one contents" "$(grep -o '<nav class="toc"' "$t/site/index.html" | wc -l | tr -d ' ')" 1
! grep -q 'href="#combos"' "$t/site/index.html" || die "a link to a section that is not in the page"
idx=$t/site/index.html
for c in match match_caveat silent_miss uncertain_miss false_positive uncertain_false_positive control_ok implicit_reported implicit_not_reported; do
  grep -q "id=\"fc-$c\"" "$idx" || die "no filter for the class $c"
  grep -q "k-$c" "$idx" || die "no mark of the class $c"
done
for l in go dart; do
  grep -q "id=\"lang-$l\"" "$idx" || die "no card of the language $l"
  grep -q "id=\"fl-$l\"" "$idx" || die "no filter for the language $l"
done
grep -q '<svg [^>]*aria-label="[^"]*"' "$idx" || die "no chart of the history"
check "points of the history" "$(grep -o '<line class="dot"' "$idx" | wc -l | tr -d ' ')" 2
check "rows of the table" "$(grep -o '<tr data-lang=' "$idx" | wc -l | tr -d ' ')" 4
check "silent_miss of the headline" "$(grep -o 'class="num">[0-9]*' "$idx" | grep -o '[0-9]*$')" 1
grep -q '<li class="k k-uncertain_miss[^>]*><span class="sw part"' "$idx" || die "no hatched mark in the list of classes"
grep -q '<li class="k k-control_ok[^>]*><span class="sw ring"' "$idx" || die "no ring mark in the list of classes"
[ -s "$t/site/site.css" ] || die "no site.css"
grep -q 'prefers-color-scheme: dark' "$t/site/site.css" || die "no dark mode"
grep -q '^\.lead, \.sub { max-width: var(--measure)' "$t/site/site.css" || die "no measure for the paragraphs"
grep -q 'td\.r, th\.r.*tabular-nums' "$t/site/site.css" || die "numbers are not tabular"
grep -q 'rel="stylesheet" href="site.css"' "$idx" || die "the page does not link site.css"
! grep -Eqi '(src|href)="https?://(fonts|cdn)|@import|url\(http' "$idx" "$t/site/site.css" || die "an external file"
# A language name with special characters stays inside its attribute, its id and its CSS string.
mk "$t/odd" cccc
printf 'x"y<z></style><b>&\tf\tcall\to1\tf\tm:1\tm:2\ttrue\tfalse\tmatch\n' >> "$t/odd/rows.tsv"
scripts/ci/pages-build.sh "$t/odd" "$t/site3" >/dev/null 2>&1 || die "a special language name failed"
odd=$t/site3/index.html
grep -q 'id="fl-x&quot;y&lt;z&gt;&lt;/style&gt;&lt;b&gt;&amp;"' "$odd" || die "the language name is not escaped in the id of the filter"
grep -q 'id="lang-x&quot;y&lt;z&gt;' "$odd" || die "the language name is not escaped in the id of the card"
check "style elements" "$(grep -o '</style>' "$odd" | wc -l | tr -d ' ')" 1
! grep -q '<b>&' "$odd" || die "a language name is in the page as it is"
grep -qF '[id="fl-x\"y\3c z>\3c /style>\3c b>&"]' "$odd" || die "the language name is not escaped in the CSS selector"
# A control character in a language name is the escape of its code point in the CSS selector (not one replacement for all of them).
mk "$t/ctl" gggg
printf 'a\001b\037c\177\tf\tcall\to1\tf\tm:1\tm:2\ttrue\tfalse\tmatch\n' >> "$t/ctl/rows.tsv"
scripts/ci/pages-build.sh "$t/ctl" "$t/site5" >/dev/null 2>&1 || die "a control character in a language name failed"
grep -qF '[id="fl-a\1 b\1f c\7f "]' "$t/site5/index.html" || die "a control character is not escaped as its code point"
# The boundary: an old line of history (the total has no implicit_* key) and a new one. The column of the change says "counting changed", not a number, and the line of the trend is cut there:
# the segment that crosses it is dashed and marked, and the line is two (here: no polyline of one point).
mk "$t/new" hhhh
mkdir -p "$t/site6"
echo '{"rivus":"oldold","rivus_bench":"31287a9595db55b5cf791989b62f73924f28d43e","total":{"silent_miss":3},"langs":{"go":{"silent_miss":3}}}' > "$t/site6/history.jsonl"
scripts/ci/pages-build.sh "$t/new" "$t/site6" >/dev/null 2>&1 || die "a boundary in the history failed"
check "boundary in the table" "$(grep -o '<td class="r z">counting changed</td>' "$t/site6/index.html" | wc -l | tr -d ' ')" 1
! grep -q '▲\|▼' "$t/site6/index.html" || die "a difference is shown across the boundary"
check "dashed segment across the boundary" "$(grep -o '<line class="ln cut"' "$t/site6/index.html" | wc -l | tr -d ' ')" 1
check "mark of the boundary in the trend (at the latest point: ends at the point)" "$(grep -o 'class="cutlab end" style="left:100%' "$t/site6/index.html" | wc -l | tr -d ' ')" 1
check "no polyline across the boundary" "$(grep -o '<polyline class="ln"' "$t/site6/index.html" | wc -l | tr -d ' ')" 0
# The label of the boundary at the latest point must not cover the .lab of the point before it, and must stay inside the .tg (the card has p.sub right above it).
# There is no browser here, so the boxes are computed from the styles (percent of the plot) for a narrow plot (300 px wide, so the height of .tg of @media (max-width: 760px)) and the sizes of site.css, which are read from it:
# 14px text, 5 full-width characters (70px), 8.5px a digit, .lab and .cutlab.end lifted by their translateY, the plot starting at the top of .in.
# .now is not in the plot but in its own column on the right (.lc), so it cannot meet the label in x.
# The fixture is 13 points (12 intervals, 8.3% of the plot each, the narrowest the label is drawn at), the highest of them near the start, and the latest two both high (5, 5, the top 6):
# the label of the boundary at the midpoint of the last interval (before the fix) lands on the .lab of the point before; above the higher point it does not.
css=scripts/ci/pages/site.css
inTop=$(sed -n 's/^\.trend \.tg \.in {[^}]*top: \([0-9]*\)px.*/\1/p' "$css")
inBottom=$(sed -n 's/^\.trend \.tg \.in {[^}]*bottom: \([0-9]*\)px.*/\1/p' "$css")
tgH=$(sed -n 's/^@media (max-width: 760px) {[^}]*\.trend \.tg { height: \([0-9]*\)px.*/\1/p' "$css")
labLift=$(sed -n 's/^\.trend \.tg \.lab {.*calc(-100% - \([0-9]*\)px).*/\1/p' "$css")
endLift=$(sed -n 's/^\.trend \.tg \.cutlab\.end {.*calc(-100% - \([0-9]*\)px).*/\1/p' "$css")
[ -n "$inTop" ] && [ -n "$inBottom" ] && [ -n "$tgH" ] && [ -n "$labLift" ] && [ -n "$endLift" ] || die "the sizes of the trend are not in site.css (in $inTop/$inBottom, tg $tgH, lab $labLift, end $endLift)"
mk "$t/newM" mmmm
printf 'go\tsm\tcall\tz%s\tf\tm:1\tm:2\ttrue\tfalse\tsilent_miss\tfalse\tfalse\n' 1 2 3 4 >> "$t/newM/rows.tsv" # the silent_miss rows: 1 + 4 = 5 with the one of mk
mkdir -p "$t/siteM"
n=0
for v in 1 6 2 3 4 2 3 4 2 3 4 5; do
  n=$((n + 1))
  echo '{"rivus":"old'$n'","rivus_bench":"31287a9595db55b5cf791989b62f73924f28d43e","total":{"silent_miss":'$v'},"langs":{"go":{"silent_miss":'$v'}}}' >> "$t/siteM/history.jsonl"
done
scripts/ci/pages-build.sh "$t/newM" "$t/siteM" >/dev/null 2>&1 || die "a boundary at the latest point of 13 points failed"
check "silent_miss at the latest point of 13" "$(jq -s '.[-1].total.silent_miss' "$t/siteM/history.jsonl")" 5
check "mark of the boundary in 13 points" "$(grep -o 'class="cutlab end" style="left:100%' "$t/siteM/index.html" | wc -l | tr -d ' ')" 1
sed -n '/id="trend"/,/By commit/p' "$t/siteM/index.html" | grep -o '<span class="\(cutlab end\|lab\)" style="[^"]*">[^<]*' > "$t/boxes.txt"
awk -F'[:;%"<>]+' -v W=300 -v IT="$inTop" -v IB="$inBottom" -v TG="$tgH" -v LL="$labLift" -v EL="$endLift" '
  /cutlab end/ { for (i = 1; i <= NF; i++) { if ($i ~ /left$/) cl = $(i+1); if ($i ~ /top$/) ct = $(i+1) } c = 1 }
  /class="lab"/ { for (i = 1; i <= NF; i++) { if ($i ~ /left$/) l = $(i+1); if ($i ~ /top$/) t = $(i+1) } lx[++nl] = l * W / 100; lv[nl] = $(NF); ly[nl] = t }
  END {
    if (!c || !nl) { print "missing cutlab or lab"; exit 2 }
    H = TG - IT - IB
    cx1 = cl * W / 100; cx0 = cx1 - 70; cb = IT + ct * H / 100 - EL; ctp = cb - 14
    # the .lab of the point before the latest: the last of them (the one at 8.3% from the right edge)
    lx0 = lx[nl] - 8.5 * length(lv[nl]) / 2; lx1 = lx[nl] + 8.5 * length(lv[nl]) / 2; lb = IT + ly[nl] * H / 100 - LL; ltp = lb - 14
    printf "cutlab x %.1f..%.1f y %.1f..%.1f; lab x %.1f..%.1f y %.1f..%.1f\n", cx0, cx1, ctp, cb, lx0, lx1, ltp, lb
    # the worst case: the higher of the two points is the top of the history (top: 0% of the plot)
    if (IT - EL - 14 < 0) { printf "the label of the boundary at a point at the top of the plot sticks out of .tg by %dpx\n", EL + 14 - IT; exit 3 }
    if (ctp < 0) { print "the label of the boundary sticks out of the top of .tg"; exit 3 }
    if (cx0 < lx1 && lx0 < cx1 && ctp < lb && ltp < cb) { print "overlap"; exit 1 }
  }' "$t/boxes.txt" || die "the label of the boundary at the latest point covers the label of the point before it, or sticks out of .tg"
# no boundary, no mark
check "no mark without a boundary" "$(grep -o 'class="cutlab"' "$t/site/index.html" | wc -l | tr -d ' ')" 0
# Three lines (old, new, new): the line goes on after the boundary.
mk "$t/new2" iiii
scripts/ci/pages-build.sh "$t/new2" "$t/site6" >/dev/null 2>&1 || die "a boundary and a line after it failed"
check "polyline after the boundary" "$(grep -o '<polyline class="ln"' "$t/site6/index.html" | wc -l | tr -d ' ')" 1
# The line is a step: from the point before it runs level, then changes at the next point (3 points for 2: no slanted segment).
check "polyline is a step" "$(grep -o '<polyline class="ln" points="[^"]*"' "$t/site6/index.html" | sed 's/.*points="//; s/"$//' | awk '{ split($1, a, ","); split($2, b, ","); split($3, c, ","); print (NF == 3 && a[2] == b[2] && b[1] == c[1]) ? "step" : "slanted" }')" step
# ... and for more points: a horizontal and a vertical segment alternate all the way (12 points of the old lines of the 13: 23 vertices).
check "polyline of many points is a step" "$(grep -o '<polyline class="ln" points="[^"]*"' "$t/siteM/index.html" | sed 's/.*points="//; s/"$//' | awk '{
  ok = (NF >= 5 && NF % 2 == 1)
  for (i = 2; i <= NF; i++) { split($(i-1), p, ","); split($i, q, ","); if (i % 2 == 0 ? p[2] != q[2] : p[1] != q[1]) ok = 0 }
  print ok ? "step " NF : "slanted " NF }')" "step 23"
check "still one boundary" "$(grep -o 'class="cutlab"' "$t/site6/index.html" | wc -l | tr -d ' ')" 1
# A scale gate that fails: the page and the history of the commit are written and published first, and then the build fails.
scale_fail() { # <artifact dir>: a report whose gate failed, as CI keeps it
  mkdir -p "$1/scale"
  echo '{"time":"2026-01-01T00:00:00Z","ok":false,"failures":["scc adds_total 2.9 > 2.5"],"elapsed_seconds":1,"shapes":[{"name":"scc","param":"ring","gate":["adds_total"],"max_ratio":2.5,"runs":[{"n":200,"work":{"adds_total":1000},"duration_ms":5,"wall_ms":6,"peak_memory_bytes":1000000},{"n":400,"work":{"adds_total":2900},"duration_ms":9,"wall_ms":10,"peak_memory_bytes":1000000}],"ratios":[{"metric":"adds_total","from_n":200,"to_n":400,"from":1000,"to":2900,"ratio":2.9,"gated":true,"limit":2.5,"ok":false}]}]}' > "$1/scale/scale.json"
}
mk "$t/sf" jjjj
scale_fail "$t/sf"
! scripts/ci/pages-build.sh "$t/sf" "$t/site7" >/dev/null 2>&1 || die "a failed scale gate passed"
check "history line of a failed gate" "$(jq -c 'select(.rivus == "jjjj") | .scale.ok' "$t/site7/history.jsonl")" false
grep -q 'gate: failed' "$t/site7/index.html" || die "the page does not say the gate failed"
# with $PAGES_GATE_FAILED_FILE (as pages.yml runs it) the script succeeds and says so in that file, so that the workflow can publish and fail after
mk "$t/sf2" llll
scale_fail "$t/sf2"
PAGES_GATE_FAILED_FILE="$t/flag" scripts/ci/pages-build.sh "$t/sf2" "$t/site9" >/dev/null 2>&1 || die "a failed gate with the file for it failed the script"
[ -s "$t/flag" ] || die "a failed gate did not write the file for it"
grep -q 'gate: failed' "$t/site9/index.html" || die "no failed gate in the page of the run with the file"
rm -f "$t/flag"
mk "$t/sf3" mmmm
PAGES_GATE_FAILED_FILE="$t/flag" scripts/ci/pages-build.sh "$t/sf3" "$t/site10" >/dev/null 2>&1 || die "a run without a failed gate failed"
[ ! -e "$t/flag" ] || die "the file for a failed gate was written without one"
[ -s "$t/site7/latest/scale/scale.json" ] || die "the report of the failed gate is not in latest/"
check "values of the failed gate in coverage.json" "$(jq -c .scale.ok "$t/site7/coverage.json")" false
# a report that says it failed and has no shape is not a failed gate: nothing is published
mk "$t/sn" kkkk
mkdir -p "$t/sn/scale"
echo '{"time":"2026-01-01T00:00:00Z","ok":false,"failures":[],"shapes":[]}' > "$t/sn/scale/scale.json"
! scripts/ci/pages-build.sh "$t/sn" "$t/site8" >/dev/null 2>&1 || die "a failed report with no shape passed"
[ ! -e "$t/site8/index.html" ] || die "a page was written for a report with no shape"
# a ratio past 90% of its limit gets the same mark in the rows of <details> as in the closed cell
near=$(jq -n -r -L scripts/ci/pages 'include "scale"; {ratios:[{metric:"m",from_n:1,to_n:2,ratio:2.4,limit:2.5,ok:true},{metric:"m",from_n:2,to_n:4,ratio:1,limit:2.5,ok:true}]} | sc_ratios({})')
check "ratio near its limit in the rows of details" "$(printf '%s' "$near" | grep -o '<span class="nearr">[^<]*▲</span>' | wc -l | tr -d ' ')" 1
# PAGES_REQUIRE_SCALE=1 (as pages.yml runs it): an artifact without scale/scale.json fails and publishes nothing; without the variable it passes (checked above)
mk "$t/sr" nnnn
! PAGES_REQUIRE_SCALE=1 scripts/ci/pages-build.sh "$t/sr" "$t/site11" >/dev/null 2>&1 || die "a missing scale report passed with PAGES_REQUIRE_SCALE=1"
[ ! -e "$t/site11/index.html" ] || die "a page was written for a missing scale report"
mk "$t/sr2" oooo
scale_fail "$t/sr2"
PAGES_REQUIRE_SCALE=1 PAGES_GATE_FAILED_FILE="$t/flag2" scripts/ci/pages-build.sh "$t/sr2" "$t/site12" >/dev/null 2>&1 || die "a present scale report failed with PAGES_REQUIRE_SCALE=1"
# The default flags (bench-flow.sh: default/rows.tsv, only the rows of type string): its counts go into coverage.json and the page has the table; an artifact without it has null.
check "default_flags without the directory" "$(jq -c '.default_flags' "$t/site/coverage.json")" null
mk "$t/df" eeee
mkdir -p "$t/df/default"
printf 'lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox\nlang-go\tf\tcall\ts1\tf\tm:1\tm:2\ttrue\tfalse\tmatch\tfalse\tfalse\ngo\tf\tcall\ts2\tf\tm:1\tm:2\ttrue\tfalse\tsilent_miss\tfalse\tfalse\n' > "$t/df/default/rows.tsv"
scripts/ci/pages-build.sh "$t/df" "$t/sitedf" >/dev/null 2>&1 || die "an artifact with default/rows.tsv failed"
check "default_flags total" "$(jq -c '.default_flags.total | {match, silent_miss}' "$t/sitedf/coverage.json")" '{"match":1,"silent_miss":1}'
check "default_flags flags" "$(jq -c '.default_flags.rivus_flags | index("-numeric-taint")' "$t/sitedf/coverage.json")" null
grep -q 'id="default-flags"' "$t/sitedf/index.html" || die "the page has no table of the default flags"
[ -s "$t/sitedf/latest/default/rows.tsv" ] || die "default/rows.tsv is not in latest/"
# The combos (bench-flow.sh: combos.json of benchcmp combos): the counts per context go into coverage.json as they are; an artifact without it has null.
check "combos without the file" "$(jq -c '.combos' "$t/site/coverage.json")" null
mk "$t/cb" cccc
printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":["rust"],"flow":{"go":{"rows":2,"total":{"match":1,"silent_miss":1},"contexts":{"call":{"rows":2,"classes":{"match":1,"silent_miss":1}}}}},"calls":{"go":{"total":{"lines":3,"edge":3},"contexts":{"call":{"lines":3,"edge":3}}}},"out_of_scope":{"go":0}}\n' > "$t/cb/combos.json"
scripts/ci/pages-build.sh "$t/cb" "$t/sitecb" >/dev/null 2>&1 || die "an artifact with combos.json failed"
check "combos: silent_miss of a context" "$(jq '.combos.flow.go.contexts.call.classes.silent_miss' "$t/sitecb/coverage.json")" 1
check "combos: calls of a context" "$(jq '.combos.calls.go.contexts.call.edge' "$t/sitecb/coverage.json")" 3
check "combos: no truth" "$(jq -c '.combos.no_truth' "$t/sitecb/coverage.json")" '["rust"]'
[ -s "$t/sitecb/latest/combos.json" ] || die "combos.json is not in latest/"
# the history has the totals per language (not the contexts); a line of before (no combos) is read, and an artifact without combos.json adds a line without the field
check "combos: totals in the history" "$(jq -c '.combos | [.flow.go.rows, .flow.go.total.silent_miss, .calls.go.edge, (.flow.go | has("contexts"))]' "$t/sitecb/history.jsonl")" '[2,1,3,false]'
check "combos: no field in a line without them" "$(jq -c 'has("combos")' "$t/site/history.jsonl" | sort -u)" false
# the page: a section with the tables of the flow and of the calls per language and context, the silent_miss marked, and the history; none without combos.json
cbi=$t/sitecb/index.html
grep -q 'id="combos"' "$cbi" || die "no section of the combos"
grep -q 'id="combos-flow"' "$cbi" || die "no table of the flow of the combos"
grep -q 'id="combos-calls"' "$cbi" || die "no table of the calls of the combos"
check "combos: rows of the flow table (a context and the total)" "$(sed -n 's/.*<table id="combos-flow">\(.*\)<\/table><p class="sub">The marks of the columns.*/\1/p' "$cbi" | grep -o '<tr class="[a-z]*"><td>go</td><td>arg</td>' | wc -l | tr -d ' ')" 2
grep -q '<tr class="first"><td>go</td><td>arg</td><td>call</td><td class="r">2</td>' "$cbi" || die "no row of the context call"
grep -q '<td class="r ngr">1</td>' "$cbi" || die "the silent_miss of a context is not marked"
grep -q 'combos-flow.*<th class="r k k-silent_miss" title="silent miss"><span class="sw " aria-hidden="true"></span></th><th class="r k k-false_positive"' "$cbi" || die "the classes of the combos are not in the order of the weight"
grep -q '<div class="mini" role="img" aria-label="silent miss 1, match 1">' "$cbi" || die "no band of a context"
grep -q 'Languages with no combos truth (rust' "$cbi" || die "no note of the languages without truth"
grep -q 'href="latest/combo-rows.tsv"' "$cbi" || die "no link to combo-rows.tsv"
grep -q 'Trend by commit (1 / 1)' "$cbi" || die "no history of the combos"
! grep -q 'id="combos"' "$t/site/index.html" || die "a section of the combos without combos.json"
# the history of the combos leaves out the lines without them
mk "$t/cb2" cbcb; cp "$t/cb/combos.json" "$t/cb2/"
cp "$t/sitecb/history.jsonl" "$t/hcb"; echo '{"rivus":"oldold","rivus_bench":"x","total":{"silent_miss":3},"langs":{"go":{"silent_miss":3}}}' > "$t/sitecb/history.jsonl"; cat "$t/hcb" >> "$t/sitecb/history.jsonl"
scripts/ci/pages-build.sh "$t/cb2" "$t/sitecb" >/dev/null 2>&1 || die "a second artifact with combos.json failed"
grep -q 'Trend by commit (2 / 2)</summary>' "$cbi" || die "the history of the combos does not have the two lines with them"
# a language name with special characters is escaped in the tables of the combos
mk "$t/cbx" cbxx
jq '.flow["a<b"] = .flow.go' "$t/cb/combos.json" > "$t/cbx/combos.json"
scripts/ci/pages-build.sh "$t/cbx" "$t/sitecbx" >/dev/null 2>&1 || die "a special language name in combos.json failed"
grep -q '<td>a&lt;b</td>' "$t/sitecbx/index.html" || die "the language name of the combos is not escaped"
! grep -q '<td>a<b</td>' "$t/sitecbx/index.html" || die "a language name of the combos is in the page as it is"
# the return direction (rivus-bench v0.11.0): "<lang>:ret" is a language of its own in combos.json, and the tables split it into the columns Language and Direction
mk "$t/cbr" cbrr; cp "$t/cb/combos.json" "$t/cbr/"
jq '.languages += ["go:ret"] | .no_truth += ["dart:ret"] | .flow["go:ret"] = {rows: 3, total: {match: 2, silent_miss: 1}, contexts: {call: {rows: 3, classes: {match: 2, silent_miss: 1}}}} | .calls["go:ret"] = {total: {lines: 2, edge: 1, silent_miss: 1, extra: 4}, contexts: {call: {lines: 2, edge: 1, silent_miss: 1}}} | .out_of_scope["go:ret"] = 0' "$t/cb/combos.json" > "$t/cbr/combos.json"
scripts/ci/pages-build.sh "$t/cbr" "$t/sitecbr" >/dev/null 2>&1 || die "an artifact with go:ret in combos.json failed"
cri=$t/sitecbr/index.html
check "combos: silent_miss of a context of the return direction" "$(jq '.combos.flow["go:ret"].contexts.call.classes.silent_miss' "$t/sitecbr/coverage.json")" 1
grep -q '<tr class="first"><td>go</td><td>ret</td><td>call</td><td class="r">3</td>' "$cri" || die "no row of the return direction in the flow table"
grep -q '<tr class="first"><td>go</td><td>arg</td><td>call</td><td class="r">2</td>' "$cri" || die "the argument direction is not in the flow table next to the return one"
check "combos: rows of the calls table of the return direction" "$(grep -o '<tr class="[a-z]*"><td>go</td><td>ret</td><td>' "$cri" | wc -l | tr -d ' ')" 4
grep -q 'dart return direction' "$cri" || die "the return direction of Dart (no ground truth) is not said"
check "combos: the history has the return direction" "$(jq -c '.combos | [.flow["go:ret"].rows, .calls["go:ret"].edge]' "$t/sitecbr/history.jsonl")" '[3,1]'
grep -q '<td>go</td><td>ret</td><td class="r">3</td>' "$cri" || die "the history does not name the direction"
# a callee in another module (rivus-bench v0.18.0): "<lang>:xmod" with the contexts xmod and xwork, in the order of the contexts after the others
mk "$t/cbm" cbmm
jq '.languages += ["go:xmod"] | .no_truth += ["dart:xmod"] | .flow["go:xmod"] = {rows: 4, total: {match: 3, silent_miss: 1}, contexts: {xwork: {rows: 1, classes: {match: 1}}, xmod: {rows: 3, classes: {match: 2, silent_miss: 1}}}} | .calls["go:xmod"] = {total: {lines: 4, edge: 4, extra: 0}, contexts: {xwork: {lines: 1, edge: 1}, xmod: {lines: 3, edge: 3}}} | .out_of_scope["go:xmod"] = 0' "$t/cb/combos.json" > "$t/cbm/combos.json"
scripts/ci/pages-build.sh "$t/cbm" "$t/sitecbm" >/dev/null 2>&1 || die "an artifact with go:xmod in combos.json failed"
cmi=$t/sitecbm/index.html
grep -q '<tr class="first"><td>go</td><td>xmod</td><td>xmod</td><td class="r">3</td>' "$cmi" || die "no row of the context xmod in the flow table"
grep -q '<td>go</td><td>xmod</td><td>xwork</td><td class="r">1</td>' "$cmi" || die "no row of the context xwork in the flow table"
check "combos: xmod comes before xwork" "$(grep -o '<td>go</td><td>xmod</td><td>x[a-z]*</td>' "$cmi" | sed -n 1,2p | sed 's/<[^>]*>/ /g' | tr -s ' ' | tr '\n' ',')" ' go xmod xmod , go xmod xwork ,'
grep -q 'dart other module' "$cmi" || die "the other-module direction of Dart (no ground truth) is not said"
check "combos: the history has the other module" "$(jq -c '.combos | [.flow["go:xmod"].rows, .calls["go:xmod"].edge]' "$t/sitecbm/history.jsonl")" '[4,4]'
# the async contexts (rivus-bench v0.19.0): "<lang>:async" with the contexts await, then, listen, awaitfor and their return direction "<ctx>:ret", in the order of rivus-bench
mk "$t/cba" cbaa
jq '.languages += ["dart:async"] | .no_truth += ["swift:async"] | .flow["dart:async"] = {rows: 5, total: {match: 4, false_positive: 1}, contexts: {"then:ret": {rows: 1, classes: {false_positive: 1}}, "await:ret": {rows: 1, classes: {match: 1}}, then: {rows: 1, classes: {match: 1}}, await: {rows: 2, classes: {match: 2}}}} | .calls["dart:async"] = {total: {lines: 5, edge: 5, extra: 0}, contexts: {"await:ret": {lines: 1, edge: 1}, await: {lines: 4, edge: 4}}} | .out_of_scope["dart:async"] = 0' "$t/cb/combos.json" > "$t/cba/combos.json"
scripts/ci/pages-build.sh "$t/cba" "$t/sitecba" >/dev/null 2>&1 || die "an artifact with dart:async in combos.json failed"
check "combos: the async contexts are in the order of rivus-bench" "$(grep -o '<td>dart</td><td>async</td><td>[a-z:]*</td>' "$t/sitecba/index.html" | sed -n 1,4p | sed 's/<[^>]*>/ /g' | tr -s ' ' | tr '\n' ',')" ' dart async await , dart async await:ret , dart async then , dart async then:ret ,'
grep -q 'swift async' "$t/sitecba/index.html" || die "the async direction of an unmeasured language (no ground truth) is not said"
# the combos of the default flags (bench-flow-default.sh: default/combos.json, the rows of type string, no calls): coverage.json has them, and the section a table of
# its own with the languages that have such rows (dart, with none, is left out); an artifact without it has null and no such table
check "combos_default without the file" "$(jq -c '.combos_default' "$t/sitecb/coverage.json")" null
! grep -q 'id="combos-flow-default"' "$cbi" || die "a table of the combos of the default flags without default/combos.json"
mk "$t/cbd" cbdd; cp "$t/cb/combos.json" "$t/cbd/"; mkdir -p "$t/cbd/default"
printf '{"rivus_flags":["-no-project-rules"],"languages":["dart","go"],"no_truth":[],"flow":{"dart":{"rows":0,"total":{},"contexts":{}},"go":{"rows":3,"total":{"match":1,"silent_miss":2},"contexts":{"call":{"rows":3,"classes":{"match":1,"silent_miss":2}}}}},"calls":null,"out_of_scope":{"go":4,"dart":5}}\n' > "$t/cbd/default/combos.json"
scripts/ci/pages-build.sh "$t/cbd" "$t/sitecbd" >/dev/null 2>&1 || die "an artifact with default/combos.json failed"
check "combos_default: silent_miss of a context" "$(jq '.combos_default.flow.go.contexts.call.classes.silent_miss' "$t/sitecbd/coverage.json")" 2
cdi=$t/sitecbd/index.html
grep -q 'id="combos-flow-default"' "$cdi" || die "no table of the combos of the default flags"
check "combos_default: rows of the table (a context and the total, go only)" "$(sed -n 's/.*<table id="combos-flow-default">\(.*\)<\/table><p class="sub">A language with no string rows.*/\1/p' "$cdi" | grep -o '<tr class="[a-z]*"><td>[a-z]*</td>' | sort -u | tr -d '\n')" '<tr class="first"><td>go</td><tr class="sum"><td>go</td>'
grep -q '<code>rivus analyze -no-project-rules</code> (without <code>-numeric-taint</code>)' "$cdi" || die "the flags of the combos of the default flags are not said"
grep -q 'href="latest/default/combos.json"' "$cdi" || die "no link to default/combos.json"
[ -s "$t/sitecbd/latest/default/combos.json" ] || die "default/combos.json is not in latest/"
printf '[]\n' > "$t/cbd/default/combos.json"
! scripts/ci/pages-build.sh "$t/cbd" "$t/sitecbd2" >/dev/null 2>&1 || die "a default/combos.json without flow passed"
printf '[]\n' > "$t/cb/combos.json"
! scripts/ci/pages-build.sh "$t/cb" "$t/sitecb2" >/dev/null 2>&1 || die "a combos.json without flow passed"
# The programs (benchcmp programs, bench-programs-measure.sh: programs/programs.json, and the default flags in programs/default/programs.json): coverage.json has the counts as they are,
# the page has the tables of the programs (the rows that flow, the controls per reason with control_shared, the calls), and an artifact without them has null and no section.
check "programs without the file" "$(jq -c '[.programs, .programs_default]' "$t/site/coverage.json")" '[null,null]'
! grep -q 'id="programs"' "$t/site/index.html" || die "a section of the programs without programs.json"
mk "$t/pg" gggg; mkdir -p "$t/pg/programs/default"
printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":["rust"],"flow":{"go":{"programs":{"reqhandler":{"rows":5,"classes":{"match":1,"silent_miss":1,"false_positive":1,"control_ok":1,"control_shared":1},"reasons":{"other-field":{"false_positive":1,"control_ok":1},"other-request":{"control_shared":1}}}},"total":{"rows":5,"classes":{"match":1,"silent_miss":1,"false_positive":1,"control_ok":1,"control_shared":1},"reasons":{"other-field":{"false_positive":1,"control_ok":1},"other-request":{"control_shared":1}}}}},"calls":{"go":{"programs":{"reqhandler":{"lines":3,"edge":2,"silent_miss":1,"extra":4}},"total":{"lines":3,"edge":2,"silent_miss":1,"extra":4}}},"out_of_scope":{"go":0}}\n' > "$t/pg/programs/programs.json"
printf '{"rivus_flags":[],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"reqhandler":{"rows":2,"classes":{"match":2},"reasons":{}}},"total":{"rows":2,"classes":{"match":2},"reasons":{}}}},"calls":null,"out_of_scope":{"go":3}}\n' > "$t/pg/programs/default/programs.json"
scripts/ci/pages-build.sh "$t/pg" "$t/sitepg" >/dev/null 2>&1 || die "an artifact with programs/programs.json failed"
check "programs: silent_miss of a program" "$(jq '.programs.flow.go.programs.reqhandler.classes.silent_miss' "$t/sitepg/coverage.json")" 1
check "programs: calls of a program" "$(jq '[.programs.calls.go.programs.reqhandler.edge, .programs.calls.go.total.extra]' "$t/sitepg/coverage.json" | tr -d ' \n')" '[2,4]'
check "programs: the default flags" "$(jq -c '[.programs_default.flow.go.total.rows, .programs_default.rivus_flags]' "$t/sitepg/coverage.json")" '[2,[]]'
check "programs: not in the history" "$(jq -c 'has("programs")' "$t/sitepg/history.jsonl" | sort -u)" false
pgi=$t/sitepg/index.html
for id in programs programs-flow programs-control programs-flow-default programs-control-default programs-calls; do grep -q "id=\"$id\"" "$pgi" || die "no $id in the page"; done
pgi_calls=$(grep -o 'id="programs-calls".*' "$pgi" || true)
[ -n "$pgi_calls" ] || die "no programs-calls table in the page"
grep -q 'implicit: edge</th><th class="r">implicit: uncertain</th><th class="r">implicit: no edge</th>' <<<"$pgi_calls" || die "no implicit: uncertain column in the programs calls table"
check "programs: rows of the flow table (a program and the total)" "$(grep -o '<tr class="[a-z]*"><td>go</td><td>[^<]*</td><td class="r">' "$pgi" | wc -l | tr -d ' ')" 3
grep -q 'programs-flow.*<th class="r k k-silent_miss" title="silent miss">' "$pgi" || die "the classes of the programs are not led by the silent miss"
grep -q 'control_shared</th>' "$pgi" || die "control_shared is not said in the page"
grep -q 'control_data_dependent</th>' "$pgi" || die "control_data_dependent is not said in the page"
grep -q '<td>other-request</td><td class="r z">0</td><td class="r z">0</td><td class="r z">0</td><td class="r">1</td><td class="r z">0</td>' "$pgi" || die "control_shared of other-request is not 1 in the controls table"
grep -q 'href="latest/programs/rows.tsv"' "$pgi" || die "no link to programs/rows.tsv"
grep -q '<code>rivus analyze -numeric-taint</code>' "$pgi" || die "the flags of the programs are not said"
# the order of the columns is the one of the classes above (implicit_reported before implicit_not_reported)
check "programs: implicit columns in the order of the classes" "$(grep -o 'id="programs-flow".*' "$pgi" | grep -o 'k-implicit_[a-z_]*" title' | sed -n 1,2p | tr '\n' ' ')" 'k-implicit_reported" title k-implicit_not_reported" title '
# a language whose flow or calls have no `programs` is read as having none (it does not fail)
cp "$t/pg/programs/programs.json" "$t/pg-programs.json"
printf '{"rivus_flags":[],"languages":["go"],"no_truth":[],"flow":{"go":{"total":{"rows":0,"classes":{},"reasons":{}}}},"calls":{"go":{"total":{"lines":0}}},"out_of_scope":{"go":0}}\n' > "$t/pg/programs/programs.json"
scripts/ci/pages-build.sh "$t/pg" "$t/sitepg-null" >/dev/null 2>&1 || die "a programs.json with no programs of a language failed"
grep -q 'id="programs-flow"' "$t/sitepg-null/index.html" || die "no section of the programs when a language has no programs"
cp "$t/pg-programs.json" "$t/pg/programs/programs.json"
printf '[]\n' > "$t/pg/programs/programs.json"
! scripts/ci/pages-build.sh "$t/pg" "$t/sitepg2" >/dev/null 2>&1 || die "a programs.json without flow passed"
# a program or a language with special characters is escaped
mk "$t/pgx" xxxx; mkdir -p "$t/pgx/programs"; jq '.flow["a<b"] = .flow.go | .calls["a<b"] = .calls.go' "$t/sitepg/coverage.json" >/dev/null
printf '{"rivus_flags":[],"languages":["a<b"],"no_truth":[],"flow":{"a<b":{"programs":{"p<q":{"rows":1,"classes":{"match":1},"reasons":{}}},"total":{"rows":1,"classes":{"match":1},"reasons":{}}}},"calls":null,"out_of_scope":{}}\n' > "$t/pgx/programs/programs.json"
scripts/ci/pages-build.sh "$t/pgx" "$t/sitepgx" >/dev/null 2>&1 || die "a special name in programs.json failed"
grep -q '<td>a&lt;b</td><td>p&lt;q</td>' "$t/sitepgx/index.html" || die "the names of the programs are not escaped"
! grep -q '<td>p<q</td>' "$t/sitepgx/index.html" || die "a name of a program is in the page as it is"
# implicit calls in the programs calls table: the values are in the row and in the total, and the ground-truth row is the sum of the other columns
mk "$t/pgi" iiii; mkdir -p "$t/pgi/programs"
printf '{"rivus_flags":[],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{},"total":{"rows":0}}},"calls":{"go":{"programs":{"reqhandler":{"lines":28,"edge":10,"uncertain":3,"silent_miss":1,"implicit_edge":7,"implicit_uncertain":2,"implicit_no_edge":5,"extra":4}},"total":{"lines":28,"edge":10,"uncertain":3,"silent_miss":1,"implicit_edge":7,"implicit_uncertain":2,"implicit_no_edge":5,"extra":4}}},"out_of_scope":{"go":0}}\n' > "$t/pgi/programs/programs.json"
scripts/ci/pages-build.sh "$t/pgi" "$t/sitepgi" >/dev/null 2>&1 || die "programs.json with implicit calls failed"
pgc=$(grep -o 'id="programs-calls".*' "$t/sitepgi/index.html" | sed 's/<\/table>.*//')
check "programs: rows of the calls table (a program and the total)" "$(printf '%s' "$pgc" | grep -o '<tr class="[a-z]*"><td>go</td>' | wc -l | tr -d ' ')" 2
grep -q '<td class="r">7</td><td class="r">2</td><td class="r">5</td>' <<<"$pgc" || die "implicit counts not in the programs calls table"
for row in reqhandler '<b>Total</b>'; do
  sum=$(printf '%s' "$pgc" | grep -o "<td>$row</td>.*" | sed 's/<\/tr>.*//' | grep -o '<td class="r[^"]*">[0-9]*</td>' | sed 's/.*>\([0-9]*\)<.*/\1/' | tr '\n' ' ')
  set -- $sum
  [ "$1" = $(($2 + $3 + $4 + $5 + $6 + $7)) ] || die "programs calls ($row): the ground-truth row is not edge + uncertain + silent_miss + implicit (3 columns): $sum"
done
# An artifact from before the fields (rows.tsv with 10 columns) and an old history line without them: unknown, not 0, and the page is built.
mkdir -p "$t/old"
printf 'lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\ngo\tcall\tcall\tc1\th\tmain.go:1\tmain.go:2\ttrue\tfalse\tsilent_miss\n' > "$t/old/rows.tsv"
printf '# rivus\n\n- rivus: dddd\n- rivus-bench: 31287a9595db55b5cf791989b62f73924f28d43e\n- languages: go\n' > "$t/old/summary.md"
mkcalls "$t/old" dddd
mkdir -p "$t/site4"
echo '{"rivus":"oldold","rivus_bench":"31287a9595db55b5cf791989b62f73924f28d43e","total":{"silent_miss":3},"langs":{"go":{"silent_miss":3}}}' > "$t/site4/history.jsonl"
scripts/ci/pages-build.sh "$t/old" "$t/site4" >/dev/null 2>&1 || die "an old artifact or history failed"
check "line_only of an old artifact" "$(jq -c .line_only "$t/site4/coverage.json")" null
grep -q 'unknown' "$t/site4/index.html" || die "no unknown for an old measurement"
# Many rows (more than ARG_MAX of one argument if the rows went on a command line): the build passes and counts them all.
mkdir -p "$t/big"
{ head -1 "$t/a1/rows.tsv"; awk 'BEGIN{for(i=0;i<5000;i++) printf "go\tfx%d\tcall\tid-%d-%s\tfunc\tmain.go:1:1\tmain.go:2:2\ttrue\tfalse\tmatch\tfalse\tfalse\n", i, i, "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"}'; } > "$t/big/rows.tsv"
cp "$t/a1/summary.md" "$t/big/summary.md"
cp "$t/a1/calls.tsv" "$t/a1/calls.json" "$t/a1/calls-summary.md" "$t/big/"
[ "$(jq -R -s 'split("\n") | map(select(length > 0)) | .[1:] | map(tojson) | join(",") | length' "$t/big/rows.tsv")" -gt 1000000 ] || die "the big input is not big"
scripts/ci/pages-build.sh "$t/big" "$t/sitebig" >/dev/null 2>&1 || die "a big rows.tsv failed"
check "rows of a big artifact" "$(jq .total.match "$t/sitebig/coverage.json")" 5000
check "rows of the table of a big artifact" "$(grep -o '<tr data-lang=' "$t/sitebig/index.html" | wc -l | tr -d ' ')" 5000
# A big coverage.json (a kind per row: more than 128 KiB, the limit of one argument on Linux, and more than ARG_MAX of all): the JSON never goes on a command line.
mkdir -p "$t/bigcov"
{ head -1 "$t/a1/rows.tsv"; awk -v pad="$(printf '%1500s' '' | tr ' ' y)" 'BEGIN{for(i=0;i<2000;i++) printf "go\tfx%d\tkind-%d-%s\tid%d\tfunc\tmain.go:1:1\tmain.go:2:2\ttrue\tfalse\tmatch\tfalse\tfalse\n", i, i, pad, i}'; } > "$t/bigcov/rows.tsv"
cp "$t/a1/summary.md" "$t/bigcov/summary.md"
cp "$t/a1/calls.tsv" "$t/a1/calls.json" "$t/a1/calls-summary.md" "$t/bigcov/"
scripts/ci/pages-build.sh "$t/bigcov" "$t/sitebigcov" >/dev/null 2>&1 || die "a big coverage.json failed"
[ "$(wc -c < "$t/sitebigcov/coverage.json")" -gt 3000000 ] || die "the big coverage.json is not big"
check "rows of a big coverage" "$(jq .total.match "$t/sitebigcov/coverage.json")" 2000
check "scale and calls of a big coverage" "$(jq -c '[.scale, (.calls.languages | length)]' "$t/sitebigcov/coverage.json")" '[null,2]'
mkdir "$t/empty"
! scripts/ci/pages-build.sh "$t/empty" "$t/site2" >/dev/null 2>&1 || die "an empty artifact passed"
# The scale watch: pages-build.sh runs scripts/ci/scale-watch.sh (it does not run unless the event is a push; here it is not), and takes the scale.json that is in the artifact
# into the history (one more field on the line), coverage.json and the page. A line of a commit that had no scale has no such field.
check "no scale field without a measurement" "$(jq -c 'has("scale")' "$t/site/history.jsonl" | sort -u | paste -sd, -)" false
check "scale of coverage.json without a measurement" "$(jq -c .scale "$t/site/coverage.json")" null
grep -q 'scale check' "$t/site/index.html" || die "no section of the scale watch without a measurement"
mk "$t/sc" eeee
mkdir -p "$t/sc/scale"
sr='{"n":%d,"work":{"adds_total":%d,"reanalyses":%d},"duration_ms":%d,"wall_ms":%d,"peak_memory_bytes":%d}'
{
  printf '{"time":"2026-01-01T00:00:00Z","go_version":"go1.27","workers":1,"ok":true,"failures":[],"elapsed_seconds":42,"shapes":['
  printf '{"name":"scc","param":"ring","gate":["adds_total"],"max_ratio":2.5,"runs":[%s,%s,%s],' "$(printf "$sr" 200 1000 100 5 50 16000000)" "$(printf "$sr" 400 2000 200 9 60 17000000)" "$(printf "$sr" 800 4100 400 17 70 20000000)"
  printf '"ratios":[{"metric":"adds_total","from_n":200,"to_n":400,"from":1000,"to":2000,"ratio":2,"gated":true,"limit":2.5,"ok":true},{"metric":"adds_total","from_n":400,"to_n":800,"from":2000,"to":4100,"ratio":2.05,"gated":true,"limit":2.5,"ok":true},{"metric":"reanalyses","from_n":200,"to_n":400,"from":100,"to":200,"ratio":2,"gated":false,"ok":true}]}'
  printf ',{"name":"dart-chain","param":"n","lang":"dart","gate":["adds_total"],"max_ratio":2.5,"runs":[%s,%s],"ratios":[]}' "$(printf "$sr" 100 800 100 5 50 16000000 | sed 's/}$/,"index_ms":400,"graph_callers_ms":12,"graph_path_ms":9}/')" "$(printf "$sr" 200 1600 200 9 60 17000000 | sed 's/}$/,"index_ms":500,"graph_callers_ms":15,"graph_path_ms":11,"extractor_ms":321,"read_ms":45}/')"
  printf ',{"name":"rust-chain","param":"n","lang":"rust","gate":["adds_total"],"max_ratio":2.5,"runs":[%s,%s],"ratios":[]}' "$(printf "$sr" 100 800 100 5 50 16000000 | sed 's/}$/,"index_ms":300,"graph_callers_ms":7,"graph_path_ms":6}/')" "$(printf "$sr" 200 1600 200 9 60 17000000 | sed 's/}$/,"index_ms":350,"graph_callers_ms":8,"graph_path_ms":7}/')"
  printf ']}\n'
} > "$t/sc/scale/scale.json"
scripts/ci/pages-build.sh "$t/sc" "$t/site" >/dev/null 2>&1 || die "an artifact with a scale failed"
check "scale in the history" "$(jq -c 'select(.rivus == "eeee") | .scale.shapes[0].runs[2].work.adds_total' "$t/site/history.jsonl")" 4100
check "the time of index of a Dart shape in the history" "$(jq -c 'select(.rivus == "eeee") | .scale.shapes[1] | [.lang, .runs[1].index_ms, .runs[1].graph_path_ms]' "$t/site/history.jsonl")" '["dart",500,11]'
check "extractor_ms and read_ms of a Dart run in the history" "$(jq -c 'select(.rivus == "eeee") | .scale.shapes[1].runs | [.[1].extractor_ms, .[1].read_ms, (.[0] | has("extractor_ms"))]' "$t/site/history.jsonl")" '[321,45,false]'
grep -q '<td class="r">321</td><td class="r">45</td>' "$t/site/index.html" || die "no extractor_ms and read_ms columns in the page"
check "a Go shape has no lang and no index in the history" "$(jq -c 'select(.rivus == "eeee") | .scale.shapes[0] | [has("lang"), (.runs[0] | has("index_ms"))]' "$t/site/history.jsonl")" '[false,false]'
grep -q 'dart-chain' "$t/site/index.html" || die "no Dart shape in the page"
check "the time of index of a Rust shape in the history" "$(jq -c 'select(.rivus == "eeee") | .scale.shapes[2] | [.lang, .runs[1].index_ms, .runs[1].graph_path_ms]' "$t/site/history.jsonl")" '["rust",350,7]'
grep -q 'rust-chain' "$t/site/index.html" || die "no Rust shape in the page"
grep -q 'index ms' "$t/site/index.html" || die "no time of index in the page"
check "elapsed in the history" "$(jq -c 'select(.rivus == "eeee") | .scale.elapsed_seconds' "$t/site/history.jsonl")" 42
check "only the gated ratios are in the history" "$(jq -c 'select(.rivus == "eeee") | .scale.shapes[0].ratios | length' "$t/site/history.jsonl")" 2
check "lines before are unchanged" "$(jq -c 'select(.rivus == "aaaa") | has("scale")' "$t/site/history.jsonl")" false
check "scale of coverage.json" "$(jq -c .scale.shapes[0].name "$t/site/coverage.json")" '"scc"'
check "schema is still 1" "$(jq .schema "$t/site/coverage.json")" 1
grep -q 'id="scale"' "$t/site/index.html" || die "no section of the scale"
grep -q 'class="sp"' "$t/site/index.html" || die "no chart of the scale"
grep -q '<span class="rt okr">adds_total 400→800 2.05 / 2.5</span>' "$t/site/index.html" || die "the cell of the ratios is not the one closest to its limit"
grep -q '<div class="rl">adds_total <span class="okr">200→400 2</span> · <span class="okr">400→800 2.05</span> (≤ 2.5)</div></div></details>' "$t/site/index.html" || die "no line per metric of all ratios in the details"
check "points of the history of silent_miss: the same number is left out" "$(sed -n '/id="trend"/,/By commit/p' "$t/site/index.html" | grep -o '<line class="dot"' | wc -l | tr -d ' ')" 2
# a second run with the same commit does not add a line, and the page stays
scripts/ci/pages-build.sh "$t/sc" "$t/site" >/dev/null 2>&1 || die "rerun with a scale failed"
check "lines after a rerun with a scale" "$(wc -l < "$t/site/history.jsonl" | tr -d ' ')" 3
# a history of a measurement with a scale and a next one: the chart has both
mk "$t/sc2" ffff; cp -R "$t/sc/scale" "$t/sc2/scale"
scripts/ci/pages-build.sh "$t/sc2" "$t/site" >/dev/null 2>&1 || die "a second scale failed"
grep -q 'aria-label="scc adds_total: 4100, 4100"' "$t/site/index.html" || die "the trend of the scale has not two points"
# The calls: coverage.json has them with the two commits, history.jsonl has a line of them per commit (the old lines have none), the page has the section with the implicit columns and the link to calls.tsv.
check "calls: commit of rivus" "$(jq -r .calls.rivus "$t/site/coverage.json")" ffff
check "calls: commit of rivus-bench" "$(jq -r .calls.rivus_bench "$t/site/coverage.json")" 31287a9595db55b5cf791989b62f73924f28d43e
check "calls: languages" "$(jq -c .calls.languages "$t/site/coverage.json")" '["dart","go"]'
check "calls: lines of go" "$(jq .calls.langs.go.lines "$t/site/coverage.json")" 10
check "calls: implicit of dart" "$(jq -c '[.calls.langs.dart.implicit_edge, .calls.langs.dart.implicit_no_edge]' "$t/site/coverage.json")" '[1,1]'
check "calls: total silent_miss" "$(jq .calls.total.silent_miss "$t/site/coverage.json")" 1
check "calls: total lines" "$(jq .calls.total.lines "$t/site/coverage.json")" 17
check "calls: total extra" "$(jq .calls.total.extra "$t/site/coverage.json")" 5
check "calls: total extra_unprobed" "$(jq .calls.total.extra_unprobed "$t/site/coverage.json")" 2
check "calls in the history" "$(jq -c 'select(.rivus == "ffff") | [.calls.rivus, .calls.langs.go.edge]' "$t/site/history.jsonl")" '["ffff",5]'
check "the flow is untouched in the history" "$(jq -c 'select(.rivus == "ffff") | .langs | keys' "$t/site/history.jsonl")" '["dart","go"]'
grep -q 'id="calls"' "$t/site/index.html" || die "no section of the calls"
grep -q 'id="calls-dart"' "$t/site/index.html" || die "no row of dart in the calls"
grep -q 'href="latest/calls.tsv"' "$t/site/index.html" || die "no link to calls.tsv"
grep -q 'implicit: no edge' "$t/site/index.html" || die "no implicit column in the calls"
[ -s "$t/site/latest/calls.tsv" ] || die "calls.tsv is not in latest/"
check "rows of the calls table" "$(grep -o '<tr id="calls-' "$t/site/index.html" | wc -l | tr -d ' ')" 2
# a line of history from before the calls has no field: it is not in the trend of the calls, and the page is built
mkdir -p "$t/site11"
echo '{"rivus":"oldold","rivus_bench":"31287a9595db55b5cf791989b62f73924f28d43e","total":{"silent_miss":3},"langs":{"go":{"silent_miss":3}}}' > "$t/site11/history.jsonl"
mk "$t/c1" nnnn
scripts/ci/pages-build.sh "$t/c1" "$t/site11" >/dev/null 2>&1 || die "an old history without calls failed"
check "calls in the trend (the old line has none)" "$(sed -n '/id="calls"/,$p' "$t/site11/index.html" | grep -o 'Trend by commit (2 / 2)' | wc -l | tr -d ' ')" 1
# no calls, a calls.json without a line, and calls measured at another commit than the flow stop the build
mk "$t/nc" oooo; rm "$t/nc/calls.json"
! scripts/ci/pages-build.sh "$t/nc" "$t/siteX1" >/dev/null 2>&1 || die "an artifact without calls.json passed"
mk "$t/zl" pppp; echo '{"go":{"lines":0}}' > "$t/zl/calls.json"
! scripts/ci/pages-build.sh "$t/zl" "$t/siteX2" >/dev/null 2>&1 || die "calls with 0 lines passed"
mk "$t/ar" qqqq; mkcalls "$t/ar" rrrr
! scripts/ci/pages-build.sh "$t/ar" "$t/siteX3" >/dev/null 2>&1 || die "calls of another commit passed"
# Rust: pages.yml measures go,dart,rust in one job, so rows.tsv and calls.json hold three languages: the page, coverage.json and the history have the third one
mk "$t/rs" ssss
printf 'rust\tcall-direct\tcall\tr1\tf\tsrc/lib.rs:5:1\tsrc/lib.rs:6:1\ttrue\tfalse\tmatch\tfalse\tfalse\n' >> "$t/rs/rows.tsv"
jq '. + {rust: {lines: 4, edge: 3, silent_miss: 1, implicit_edge: 0, implicit_no_edge: 0, extra: 0, extra_unprobed: 0}}' "$t/rs/calls.json" > "$t/rs/calls.json.new" && mv "$t/rs/calls.json.new" "$t/rs/calls.json"
scripts/ci/pages-build.sh "$t/rs" "$t/siteR" >/dev/null 2>&1 || die "a measurement of go, dart and rust failed"
check "rust: languages of the flow" "$(jq -c '.langs | keys' "$t/siteR/coverage.json")" '["dart","go","rust"]'
check "rust: match of the flow" "$(jq .langs.rust.total.match "$t/siteR/coverage.json")" 1
check "rust: languages of the calls" "$(jq -c .calls.languages "$t/siteR/coverage.json")" '["dart","go","rust"]'
check "rust: lines of the calls" "$(jq .calls.langs.rust.lines "$t/siteR/coverage.json")" 4
check "rust: in the history" "$(jq -c '[(.langs | keys), .calls.langs.rust.edge]' "$t/siteR/history.jsonl")" '[["dart","go","rust"],3]'
grep -q 'id="lang-rust"' "$t/siteR/index.html" || die "no card of rust"
grep -q 'id="fl-rust"' "$t/siteR/index.html" || die "no filter for rust"
grep -q 'id="calls-rust"' "$t/siteR/index.html" || die "no row of rust in the calls"
# The std functions (benchcmp std, bench-std-measure.sh: std/std.json): coverage.json has the counts as they are, the page has the table (a row per kind and carry, and the total of the language),
# and an artifact without them has null and no section.
check "std without the file" "$(jq -c '.std' "$t/site/coverage.json")" null
! grep -q 'id="std"' "$t/site/index.html" || die "a section of the std functions without std.json"
mk "$t/sd" ssss; mkdir -p "$t/sd/std"
printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":["dart"],"flow":{"go":{"kinds":{"strings<":{"total":{"rows":3,"classes":{"match":1,"silent_miss":1,"false_positive":1}},"carries":{"whole":{"rows":2,"classes":{"match":1,"silent_miss":1}},"none":{"rows":1,"classes":{"false_positive":1}}}}},"total":{"total":{"rows":3,"classes":{"match":1,"silent_miss":1,"false_positive":1}},"carries":{"whole":{"rows":2,"classes":{"match":1,"silent_miss":1}},"none":{"rows":1,"classes":{"false_positive":1}}}}}}}\n' > "$t/sd/std/std.json"
scripts/ci/pages-build.sh "$t/sd" "$t/sitesd" >/dev/null 2>&1 || die "an artifact with std/std.json failed"
check "std: silent_miss of a kind" "$(jq '.std.flow.go.kinds["strings<"].carries.whole.classes.silent_miss' "$t/sitesd/coverage.json")" 1
sdi=$t/sitesd/index.html
grep -q 'id="std-flow"' "$sdi" || die "no table of the std functions in the page"
check "std: rows of the table (two kinds' carries and the two of the total)" "$(grep -o '<tr class="[a-z]*"><td>go</td><td>[^<]*\(<b>[^<]*</b>\)*[^<]*</td><td>[a-z]*</td>' "$sdi" | wc -l | tr -d ' ')" 4
grep -q '<td>strings&lt;</td>' "$sdi" || die "the name of a kind is not escaped"
grep -q 'href="latest/std/rows.tsv"' "$sdi" || die "no link to std/rows.tsv"
grep -q 'Languages with no truth yet: dart' "$sdi" || die "the language with no ground truth is not said"
printf '[]\n' > "$t/sd/std/std.json"
! scripts/ci/pages-build.sh "$t/sd" "$t/sitesd2" >/dev/null 2>&1 || die "a std.json without flow passed"
# The axes (benchcmp axes, bench-axes-measure.sh: axes/axes.json): coverage.json has the counts as they are, the page has the tables (a row per axis and per fixture, and the total of the
# language, the classes from the heaviest failure to the lightest), and an artifact without them has null and no section.
check "axes without the file" "$(jq -c '.axes' "$t/site/coverage.json")" null
! grep -q 'id="axes"' "$t/site/index.html" || die "a section of the axes without axes.json"
mk "$t/ax" aaaa; mkdir -p "$t/ax/axes"
printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":["dart"],"flow":{"go":{"programs":{},"total":{"rows":8}}},"axes":{"go":{"branch":{"pairs":2,"distinguished":1,"classes":{"match":2,"control_ok":1,"false_positive":1}},"ctx":{"pairs":2,"distinguished":2,"classes":{"match":2,"control_ok":2}},"x<y":{"pairs":1,"distinguished":0,"classes":{"silent_miss":1,"control_ok":1}}}},"fixtures":{"go":{"branch--local":{"pairs":2,"distinguished":1,"classes":{"match":2,"control_ok":1,"false_positive":1}},"ctx--call":{"pairs":2,"distinguished":2,"classes":{"match":2,"control_ok":2}}}}}\n' > "$t/ax/axes/axes.json"
scripts/ci/pages-build.sh "$t/ax" "$t/siteax" >/dev/null 2>&1 || die "an artifact with axes/axes.json failed"
check "axes: distinguished of an axis" "$(jq '.axes.axes.go.branch.distinguished' "$t/siteax/coverage.json")" 1
check "axes: not in the history" "$(jq -c 'has("axes")' "$t/siteax/history.jsonl" | sort -u)" false
axi=$t/siteax/index.html
for id in axes axes-axes axes-fixtures; do grep -q "id=\"$id\"" "$axi" || die "no $id in the page"; done
axtbl=$(grep -o 'id="axes-axes".*' "$axi" | sed 's/id="axes-fixtures".*//')
check "axes: rows of the axes table (an axis each and the total)" "$(printf '%s' "$axtbl" | grep -o '<tr class="[a-z]*"><td>go</td>' | wc -l | tr -d ' ')" 4
check "axes: the axes are in the order of rivus-bench (ctx before branch)" "$(printf '%s' "$axtbl" | grep -o '<td>\(ctx\|branch\|x&lt;y\)</td>' | tr '\n' ' ')" '<td>ctx</td> <td>branch</td> <td>x&lt;y</td> '
grep -q 'id="axes-axes"><thead><tr><th>Language</th><th>axis</th>.*k-silent_miss.*k-false_positive.*k-uncertain_miss.*k-uncertain_false_positive.*k-match_caveat.*k-match.*k-control_ok' "$axi" || die "the classes of the axes are not led by the silent miss"
grep -q '<td class="r">5</td><td class="r ngr">3</td>' "$axi" || die "the total of the axes is not summed (5 pairs, 3 distinguished)"
grep -q 'href="latest/axes/rows.tsv"' "$axi" || die "no link to axes/rows.tsv"
grep -q 'Languages with no truth yet: dart' "$axi" || die "the language with no ground truth is not said"
printf '[]\n' > "$t/ax/axes/axes.json"
! scripts/ci/pages-build.sh "$t/ax" "$t/siteax2" >/dev/null 2>&1 || die "an axes.json without axes passed"

# The codegen set (benchcmp codegen, bench-codegen-measure.sh: codegen/codegen.json): coverage.json has the counts as they are, the page has the tables per shape and per fixture and the calls,
# and an artifact without them has null (and no section).
check "codegen without the file" "$(jq -c '.codegen' "$t/site/coverage.json")" null
! grep -q 'id="codegen"' "$t/site/index.html" || die "a section of the codegen set without codegen.json"
mk "$t/cg" aaaa; mkdir -p "$t/cg/codegen"
printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":["rust"],"flow":{"go":{"programs":{},"total":{"rows":6}}},"calls":{"go":{"programs":{},"total":{"lines":4,"edge":3,"silent_miss":1}}},"shapes":{"go":{"generate":{"pairs":2,"distinguished":1,"classes":{"match":2,"control_ok":1,"false_positive":1}},"part":{"pairs":1,"distinguished":1,"classes":{"match":1,"control_ok":1}}}},"fixtures":{"go":{"generate--stringer":{"pairs":2,"distinguished":1,"classes":{"match":2,"control_ok":1,"false_positive":1}},"part--file":{"pairs":1,"distinguished":1,"classes":{"match":1,"control_ok":1}}}}}\n' > "$t/cg/codegen/codegen.json"
scripts/ci/pages-build.sh "$t/cg" "$t/sitecg" >/dev/null 2>&1 || die "an artifact with codegen/codegen.json failed"
check "codegen: distinguished of a shape" "$(jq '.codegen.shapes.go.generate.distinguished' "$t/sitecg/coverage.json")" 1
check "codegen: not in the history" "$(jq -c 'has("codegen")' "$t/sitecg/history.jsonl" | sort -u)" false
cgi=$t/sitecg/index.html
for id in codegen codegen-shapes codegen-fixtures codegen-calls; do grep -q "id=\"$id\"" "$cgi" || die "no $id in the page"; done
cgtbl=$(grep -o 'id="codegen-shapes".*' "$cgi" | sed 's/id="codegen-fixtures".*//')
check "codegen: rows of the shapes table (a shape each and the total)" "$(printf '%s' "$cgtbl" | grep -o '<tr class="[a-z]*"><td>go</td>' | wc -l | tr -d ' ')" 3
grep -q 'id="codegen-shapes"><thead><tr><th>Language</th><th>shape</th>.*k-silent_miss.*k-false_positive.*k-uncertain_miss.*k-uncertain_false_positive.*k-match_caveat.*k-match.*k-control_ok' "$cgi" || die "the classes of the codegen set are not led by the silent miss"
grep -q '<td class="r">3</td><td class="r ngr">2</td>' "$cgi" || die "the total of the codegen set is not summed (3 pairs, 2 distinguished)"
grep -q 'href="latest/codegen/rows.tsv"' "$cgi" || die "no link to codegen/rows.tsv"
grep -q 'Languages with no truth yet: rust' "$cgi" || die "the language with no ground truth is not said"
printf '[]\n' > "$t/cg/codegen/codegen.json"
! scripts/ci/pages-build.sh "$t/cg" "$t/sitecg2" >/dev/null 2>&1 || die "a codegen.json without shapes passed"
# implicit calls: the columns of the calls table are those of the programs table
mk "$t/cg3" aaaa; mkdir -p "$t/cg3/codegen"
jq '.calls.go.total += {implicit_edge:7,implicit_uncertain:2,implicit_no_edge:5}' <<'J' > "$t/cg3/codegen/codegen.json"
{"rivus_flags":[],"languages":["go"],"no_truth":[],"flow":{},"calls":{"go":{"total":{"lines":18,"edge":3,"uncertain":1,"silent_miss":0}}},"shapes":{"go":{}},"fixtures":{"go":{}}}
J
scripts/ci/pages-build.sh "$t/cg3" "$t/sitecg3" >/dev/null 2>&1 || die "codegen.json with implicit calls failed"
cgc=$(grep -o 'id="codegen-calls".*' "$t/sitecg3/index.html" | sed 's/<\/table>.*//')
grep -q 'implicit: edge</th><th class="r">implicit: uncertain</th><th class="r">implicit: no edge</th>' <<<"$cgc" || die "no implicit columns in the codegen calls table"
grep -q '<td class="r">7</td><td class="r">2</td><td class="r">5</td>' <<<"$cgc" || die "implicit counts not in the codegen calls table"
sum=$(printf '%s' "$cgc" | grep -o '<td class="r[^"]*">[0-9]*</td>' | sed 's/.*>\([0-9]*\)<.*/\1/' | tr '\n' ' ')
set -- $sum
[ "$1" = $(($2 + $3 + $4 + $5 + $6 + $7)) ] || die "codegen calls: the ground-truth row is not edge + uncertain + silent_miss + implicit (3 columns): $sum"
# calls that is not an object
jq '.calls = []' "$t/cg3/codegen/codegen.json" > "$t/cg3/c.json" && mv "$t/cg3/c.json" "$t/cg3/codegen/codegen.json"
! scripts/ci/pages-build.sh "$t/cg3" "$t/sitecg4" >/dev/null 2>&1 || die "a codegen.json whose calls is not an object passed"

# The trend draws only the points where the number changed (and the first and the latest), and a vertical divider where rivus-bench changed; history.jsonl keeps every line.
# Lines: r1..r3 (3, bench B1), r4 (3, bench B2: a divider, no point), r5 and r6 (5), then the artifact (1, another bench). Points: r1, r5, the artifact.
mk "$t/pt" r7
mkdir -p "$t/sitept"
: > "$t/sitept/history.jsonl"
for e in "r1 B1 3" "r2 B1 3" "r3 B1 3" "r4 B2 3" "r5 B2 5" "r6 B2 5"; do
  set -- $e
  echo '{"rivus":"'$1'","rivus_bench":"'$2'","total":{"silent_miss":'$3',"implicit_reported":0},"langs":{"go":{"silent_miss":'$3'}}}' >> "$t/sitept/history.jsonl"
done
scripts/ci/pages-build.sh "$t/pt" "$t/sitept" >/dev/null 2>&1 || die "a history with plateaus failed"
check "history.jsonl keeps every line" "$(wc -l < "$t/sitept/history.jsonl" | tr -d ' ')" 7
check "points of the trend: the same number is left out" "$(sed -n '/id="trend"/,/By commit/p' "$t/sitept/index.html" | grep -o '<line class="dot"' | wc -l | tr -d ' ')" 3
check "dividers where rivus-bench changed" "$(grep -o '<line class="ln bench"' "$t/sitept/index.html" | wc -l | tr -d ' ')" 2
check "title of the first divider" "$(grep -o '<title>rivus-bench [^<]*' "$t/sitept/index.html" | sed 's/.*bench //' | sed -n 1p)" B2
grep -q 'class="now"' "$t/sitept/index.html" || die "no latest value at the end of the line"
grep -q 'viewBox="0 0 1000 100" preserveAspectRatio="none"' "$t/sitept/index.html" || die "the trend is not stretched to the card"
stretched=$(sed -n '/preserveAspectRatio="none"/,/<\/svg>/p' "$t/sitept/index.html")
! grep -q '<text' <<<"$stretched" || die "text inside the stretched svg"
grep -q '3 points of 7 commits' "$t/sitept/index.html" || die "the trend does not say how many points of how many lines"
# no divider when rivus-bench is the same at every point
check "no divider with one bench" "$(grep -o '<line class="ln bench"' "$t/site/index.html" | wc -l | tr -d ' ')" 0
# the table of the details still has every line
check "the table of the details has every line" "$(grep -o 'By commit (7)' "$t/sitept/index.html" | wc -l | tr -d ' ')" 1
# the tables of the calls and the combos leave out the rows of the same numbers: the lines of go below (the same numbers) are c2 and c3 are left out, the artifact (another number) and dart (one line) stay
mkdir -p "$t/sitecs"
for r in 1 2 3; do
  echo '{"rivus":"c'$r'","rivus_bench":"B","total":{"silent_miss":1,"implicit_reported":0},"langs":{"go":{"silent_miss":1}},"calls":{"rivus":"c'$r'","rivus_bench":"B","langs":{"go":{"lines":9,"edge":5}}}}' >> "$t/sitecs/history.jsonl"
done
mk "$t/cs" c4
scripts/ci/pages-build.sh "$t/cs" "$t/sitecs" >/dev/null 2>&1 || die "calls history with plateaus failed"
grep -q 'Trend by commit (' "$t/sitecs/index.html" || die "no history of the calls"
check "calls history: rows left out (kept / all)" "$(sed -n '/id="calls"/,$p' "$t/sitecs/index.html" | grep -o 'Trend by commit ([0-9]* / [0-9]*)' | sed -n 1p)" 'Trend by commit (3 / 5)'

echo "pages-build_test: ok" >&2
