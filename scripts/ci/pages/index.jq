include "scale";
include "calls";
include "combos";
include "programs";
include "axes";
include "codegen";
include "std";
# The page (index.html) of the site. Arguments: $cov_a (--slurpfile: an array holding coverage.json; $cov is its first element), $rows (--slurpfile: an array holding the array of rows), $classes (the order of coverage.json), $hist (history.jsonl as text).
def esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
# A string for a CSS selector ("..."): the quote, the backslash, < (so that </style> cannot end the style) and the control characters are escaped; a control character
# is its code point in hexadecimal (\a for a newline).
def hex: "0123456789abcdef" as $d | if . < 16 then $d[.:. + 1] else ((. / 16 | floor) | hex) + $d[. % 16:. % 16 + 1] end;
def cssstr: "\"" + (tostring | gsub("\\\\"; "\\\\") | gsub("\""; "\\\"") | gsub("<"; "\\3c ") | gsub("(?<c>[\u0000-\u001f\u007f])"; "\\" + (.c | explode[0] | hex) + " ")) + "\"";
def sha: sub(" .*$"; "");
# The words of the page (all of scripts/ci/pages/*.jq). A word of a developer is not translated: flow, control, fixture, baseline, ratchet, gate, edge, call graph,
# callee, caller, context, shape, flag, kind, carry, program, layer, axis, variant, combos/programs/axes/codegen/std (the names of the sections, as in rivus-bench). The name of a class is
# the English one of rows.tsv and coverage.json, and the same everywhere on the page (legend, filter, aria-label, title, table). Other fixed words: "counting changed" (the point where
# silent miss was counted another way), "work (stats)" (the numbers of rivus's stats), "growth when N doubles" (the ratio of two runs of scale), LineOnly (a row that matches by line only).
def names: {match: "match", match_caveat: "match (with caveat)", silent_miss: "silent miss", uncertain_miss: "uncertain miss",
            false_positive: "false positive", uncertain_false_positive: "uncertain false positive", control_ok: "control OK", implicit_reported: "implicit flow: reported", implicit_not_reported: "implicit flow: not reported"};
# The meaning of a class (the title of an item of the legend). This is the one place that says what a class means.
def descs: {match: "a row where a value flows, and rivus reported it", match_caveat: "a row where a value flows, and rivus reported it with a caveat", silent_miss: "a row where a value flows, and rivus reported nothing and gave no uncertainty", uncertain_miss: "a row where a value flows, and rivus reported nothing but gave an uncertainty",
            false_positive: "a row where no value flows, and rivus reported it", uncertain_false_positive: "a row where no value flows, and rivus reported it with an uncertainty", control_ok: "a row where no value flows, and rivus reported nothing", implicit_reported: "an implicit flow row, and rivus reported it", implicit_not_reported: "an implicit flow row, and rivus did not report it"};
# The classes from the heaviest failure to the lightest.
def sev: ["silent_miss", "false_positive", "uncertain_miss", "uncertain_false_positive", "match_caveat", "match", "control_ok", "implicit_reported", "implicit_not_reported"];
# part: a hatched mark (the rivus said so with a caveat or an uncertainty); ring: a hollow mark (nothing to find).
def shape: if . == "uncertain_miss" or . == "uncertain_false_positive" or . == "match_caveat" then "part" elif . == "control_ok" or . == "implicit_reported" or . == "implicit_not_reported" then "ring" else "" end;
def sw: "<span class=\"sw " + shape + "\" aria-hidden=\"true\"></span>";
def pct($n; $d): if $d == 0 then "0%" else ((($n * 1000 / $d) | round) / 10 | tostring) + "%" end;
def sum: add // 0;
def link($r): "https://github.com/yagihash/rivus-bench/blob/" + ($cov_a[0].rivus_bench | sha) + "/fixtures/" + $r.lang + "/" + $r.fixture + "/" + ($r.source | split(":")[0]) + "#L" + ($r.source | split(":")[1]);
def total($t): [sev[] | $t[.] // 0] | sum;
def flowing($t): [$t.match, $t.match_caveat, $t.silent_miss, $t.uncertain_miss | . // 0] | sum;
def band($t; $cls): (total($t)) as $d
  | "<div class=\"" + $cls + "\" role=\"img\" aria-label=\"" + ([sev[] | select(($t[.] // 0) > 0) | names[.] + " " + ($t[.] | tostring)] | join(", ") | esc) + "\">"
  + ([sev[] | select(($t[.] // 0) > 0) | "<i class=\"k k-" + . + " " + shape + "\" style=\"flex:" + ($t[.] | tostring) + " 1 0\"></i>"] | join("")) + "</div>";
def list($t): (total($t)) as $d
  | "<ul class=\"cl\">" + ([sev | to_entries[] | . as $e | ($t[$e.value] // 0) as $n
      | "<li class=\"k k-" + $e.value + (if $n == 0 then " zero" else "" end) + (if $e.key == 0 then " first" else "" end) + "\" title=\"" + (descs[$e.value] | esc) + "\">" + ($e.value | sw) + "<span style=\"color:var(--ink)\">" + (names[$e.value] | esc) + "</span><span class=\"n\">" + ($n | tostring) + "</span><span class=\"p\">" + pct($n; $d) + "</span></li>"] | join("")) + "</ul>";
# A count of a mark (line_only, approx): null is a measurement from before the field (unknown, not 0).
def mk($t; $c): if $t == null then "unknown" else ($t[$c] // 0 | tostring) end;
def marks($v): "<p class=\"sub\">LineOnly (rows that match by line only, not by column): silent miss " + mk($v.line_only; "silent_miss") + " · uncertain miss " + mk($v.line_only; "uncertain_miss") + " · control OK " + mk($v.line_only; "control_ok") + " · implicit flow not reported " + mk($v.line_only; "implicit_not_reported") + "<br>Rows that got an uncertainty because the callee was approximated: match (with caveat) " + mk($v.approx; "match_caveat") + " · uncertain miss " + mk($v.approx; "uncertain_miss") + " · uncertain false positive " + mk($v.approx; "uncertain_false_positive") + "</p>";
def cells($t): ($classes | map("<td class=\"r" + (if ($t[.] // 0) == 0 then " z" else "" end) + "\">" + ($t[.] // 0 | tostring) + "</td>") | join(""));

($cov_a[0]) as $cov
| ($hist | split("\n") | map(select(length > 0) | fromjson)) as $h
| ($rows[0]) as $rows
| ($cov.total) as $T
| ($rows | length) as $N
| ($cov.languages) as $langs
# The filter rules: the radio buttons are checked in the page; a rule hides the rows that do not match.
| ([$langs[] | "main:has([id=" + ("fl-" + .  | cssstr) + "]:checked) #rows-table tbody tr:not([data-lang=" + cssstr + "]){display:none}"] + [$classes[] | "main:has([id=" + ("fc-" + . | cssstr) + "]:checked) #rows-table tbody tr:not([data-class=" + cssstr + "]){display:none}"] | join("\n")) as $filter
| ([$h[] | .total.silent_miss // 0]) as $sm
| (($sm | max) // 0 | if . < 1 then 1 else . end) as $top
# A row of history.jsonl from before the implicit flows had classes of their own (00037, #776) has no implicit_* key in its total, and counts the implicit rows in silent_miss: its silent_miss is not comparable with a newer one.
| ([$h[] | .total | has("implicit_reported")]) as $new
# The trend draws only the points where the number changed from the line before (and the first and the latest line, and the line right after a change of the way of counting): $K holds their indexes in $h, and the
# lines in between are left out of the drawing only (history.jsonl keeps all of them). $kv is the number of each point.
| ($h | length) as $hn
| ([range(0; $hn) | select(. == 0 or . == $hn - 1 or $sm[.] != $sm[. - 1] or $new[.] != $new[. - 1])]) as $K
| ($K | length) as $kn
| ([$K[] | $sm[.]]) as $kv
# The segments of the trend that cross a change of the way of counting (a line that is the first after it): see "counting changed" in the table. Positions in $K.
| ([range(1; $kn) | select($new[$K[.]] != $new[$K[. - 1]])]) as $cuts
# A segment of the line is a step (it keeps the value of the point before until the next point, and changes there), because a point is kept only where the number changed: a slanted line would look like a number that changed little by little.
# The points where rivus-bench is another commit than at the point before, even by a line that was left out between them: a vertical divider (the answers grow there, and the number may jump). Positions in $K.
| ([range(1; $kn) as $j | select([range($K[$j - 1] + 1; $K[$j] + 1) | ($h[.].rivus_bench | sha) != ($h[. - 1].rivus_bench | sha)] | any) | $j]) as $bench
# The chart is drawn in a unit box (x 0..1000, y 0..100 of the plot) that is stretched to the card; every text is HTML laid over it by percent, so that the stretch does not bend the letters.
| (if $top <= 4 then [range(0; $top + 1)] else ([0, ($top / 3 | round), ($top * 2 / 3 | round), $top] | unique) end) as $ticks
| def pxp($i): if $kn < 2 then 50 else $i * 100 / ($kn - 1) end;
  def pyp($v): 100 - ($v * 100 / $top);
  def px($i): pxp($i) * 10;
  def py($v): pyp($v);
# The body is built first: the contents (nav.toc) are read from the h2 of the sections that were really written, so a section left out has no link.
([
"<header><h1>rivus: measuring the flow of values</h1><p class=\"lead\">This measures whether rivus handles the flow of values correctly. rivus reads the fixtures of rivus-bench (with their ground truth), and the page shows, row by row, how the truth and the output of rivus compare.</p>
<div class=\"meta\"><span>rivus <b class=\"mono\">\($cov.rivus | esc)</b></span><span>rivus-bench <b class=\"mono\">\($cov.rivus_bench | esc)</b></span><span>For machines: <a href=\"coverage.json\">coverage.json</a> · <a href=\"history.jsonl\">history.jsonl</a> · <a href=\"latest/rows.tsv\">rows.tsv</a></span></div></header>",
"<section class=\"hero\" aria-label=\"silent miss\"><span class=\"num\">\($T.silent_miss // 0)</span><div class=\"what\"><strong>silent miss</strong>Rows where a value flows, but rivus reported nothing and gave no uncertainty. This is the number to bring down first.<div class=\"sub\">\(pct($T.silent_miss // 0; flowing($T))) of the \(flowing($T)) rows where a value flows (\($N) rows in all)</div><div class=\"sub\">Of these, \(mk($cov.line_only; "silent_miss")) are LineOnly (rows that match by line only, not by column). See \"Notes on the measurement\" below.</div></div></section>",
"<h2 id=\"langs\">Totals by language</h2>
<p class=\"lead\">The length of a band is the share of rows. The classes run from the heaviest failure to the lightest (the heaviest on the left). Besides colour, they differ by shape (square for a miss, triangle for a false positive, circle for a correct result) and by hatching (an uncertainty or a caveat was given). Put the cursor on an item of the legend to see what a class means.</p>
<div class=\"cards\">",
($cov.langs | to_entries[] | . as $l |
  "<section class=\"card\" id=\"lang-\($l.key | esc)\"><div class=\"top\"><h3>\($l.key | esc)</h3><span class=\"big\">\(total($l.value.total)) rows · silent miss \($l.value.total.silent_miss // 0)</span></div>",
  band($l.value.total; "band"), list($l.value.total), marks($l.value),
  "<details><summary>By kind (\($l.value.kinds | length))</summary><table class=\"kinds\"><thead><tr><th>kind</th>" + ([sev[] | "<th class=\"r k k-" + . + "\" title=\"" + (names[.] | esc) + "\">" + sw + "</th>"] | join("")) + "</tr></thead><tbody>",
  ($l.value.kinds | to_entries[] | "<tr><td>" + (.key | esc) + "</td>" + ([sev[] as $c | "<td class=\"r" + (if (.value[$c] // 0) == 0 then " z" else "" end) + "\">" + (.value[$c] // 0 | tostring) + "</td>"] | join("")) + "</tr>"),
  "</tbody></table></details></section>"),
"</div>",
(if $cov.default_flags == null then empty else
  $cov.default_flags as $d
  | "<h2 id=\"default-flags\">Default flags (string rows)</h2><p class=\"lead\">The tables above are measured with <code>-numeric-taint</code>. This table has only the rows of <code>type: string</code>, measured without <code>-numeric-taint</code>, as in <code>rivus analyze \($d.rivus_flags | join(" ") | esc)</code> (the default flags do not follow integer values, so integer rows are out of scope and not counted). The class of each row is in <a href=\"latest/default/rows.tsv\">latest/default/rows.tsv</a>.</p>",
    "<table><thead><tr><th>Language</th><th class=\"r\">Rows</th>" + ([sev[] | "<th class=\"r k k-" + . + "\" title=\"" + (names[.] | esc) + "\">" + sw + "</th>"] | join("")) + "</tr></thead><tbody>",
    ($d.langs | to_entries[] | "<tr><td>" + (.key | esc) + "</td><td class=\"r\">" + (total(.value.total) | tostring) + "</td>" + ([sev[] as $c | "<td class=\"r" + (if (.value.total[$c] // 0) == 0 then " z" else "" end) + "\">" + (.value.total[$c] // 0 | tostring) + "</td>"] | join("")) + "</tr>"),
    "<tr><td><b>Total</b></td><td class=\"r\">" + (total($d.total) | tostring) + "</td>" + ([sev[] as $c | "<td class=\"r\">" + ($d.total[$c] // 0 | tostring) + "</td>"] | join("")) + "</tr></tbody></table>"
end),
"<h2 id=\"trend\">Trend</h2><div class=\"trend\"><p class=\"sub\">Only the commits where the number of silent misses changed from the commit before are drawn (the newest is on the right; the first and the latest are always drawn; \($kn) points of \($hn) commits; the whole history is in <a href=\"history.jsonl\">history.jsonl</a>). A vertical dotted line marks where the commit of rivus-bench changed (the truth grows there, so the number may jump). Lower is better.</p>",
"<div class=\"tg\"><div class=\"yc\"><div class=\"in\">" + ([$ticks[] | "<span style=\"top:\(pyp(.))%\">\(.)</span>"] | join("")) + "</div></div>",
"<div class=\"pc\"><div class=\"in\"><svg viewBox=\"0 0 1000 100\" preserveAspectRatio=\"none\" role=\"img\" aria-label=\"Trend of silent miss (only the points where the number changed): " + ([$kv[] | tostring] | join(", ") | esc) + "\">" + ([$ticks[] | "<line class=\"ax\" x1=\"0\" y1=\"\(py(.))\" x2=\"1000\" y2=\"\(py(.))\"/>"] | join("")),
([$bench[] | "<g class=\"bn\"><line class=\"hit\" x1=\"\(px(.))\" y1=\"0\" x2=\"\(px(.))\" y2=\"100\"/><line class=\"ln bench\" x1=\"\(px(.))\" y1=\"0\" x2=\"\(px(.))\" y2=\"100\"/><title>rivus-bench " + ($h[$K[.]].rivus_bench | sha | .[0:7] | esc) + "</title></g>"] | join("")),
(if $kn > 1 then
    ([0] + $cuts) as $b | ($cuts + [$kn]) as $e
    | ([range(0; $b | length) as $k | [range($b[$k]; $e[$k])] | select(length > 1) | "<polyline class=\"ln\" points=\"" + (. as $L | ([$L[0] | "\(px(.)),\(py($kv[.]))"] + [$L[1:][] | "\(px(.)),\(py($kv[. - 1])) \(px(.)),\(py($kv[.]))"]) | join(" ")) + "\"/>"] | join(""))
    + ([$cuts[] | "<line class=\"ln cut\" x1=\"\(px(. - 1))\" y1=\"\(py($kv[. - 1]))\" x2=\"\(px(.))\" y2=\"\(py($kv[.]))\"><title>counting changed</title></line>"] | join(""))
  else "" end),
([range(0; $kn) as $j | "<line class=\"dot\" x1=\"\(px($j))\" y1=\"\(py($kv[$j]))\" x2=\"\(px($j))\" y2=\"\(py($kv[$j]))\"><title>" + ($h[$K[$j]].rivus | sha | .[0:7] | esc) + ": " + ($kv[$j] | tostring) + "</title></line>"] | join("")),
"</svg>",
# The label of a cut is drawn only where the segment is wide enough for it (the line has the same words as its <title>); the one at the latest point ends at the point, so that it does not stick out of the right edge, and sits above the higher of its two points (site.css lifts it above the .lab of the point before), so that it does not cover that .lab.
([$cuts[] | select(pxp(.) - pxp(. - 1) >= 8) | (. == $kn - 1) as $last | "<span class=\"cutlab" + (if $last then " end" else "" end) + "\" style=\"left:\(if $last then pxp(.) else (pxp(. - 1) + pxp(.)) / 2 end)%;top:\(if $last then ([py($kv[. - 1]), py($kv[.])] | min) else (py($kv[. - 1]) + py($kv[.])) / 2 end)%\">counting changed</span>"] | join("")),
([range(0; $kn - 1) as $j | select($kn <= 40 or $j == 0) | "<span class=\"lab\" style=\"left:\(pxp($j))%;top:\(pyp($kv[$j]))%\">\($kv[$j])</span>"] | join("")),
"<span class=\"xl s\">" + ($h[0].rivus | sha | .[0:7] | esc) + "</span>",
(if $kn > 1 then "<span class=\"xl e\">" + ($h[-1].rivus | sha | .[0:7] | esc) + "</span>" else "" end),
"</div></div><div class=\"lc\"><div class=\"in\"><span class=\"now\" style=\"top:\(pyp($kv[-1]))%\">\($kv[-1])</span></div></div></div>",
"<details><summary>By commit (\($hn))</summary><table><thead><tr><th>rivus</th><th>rivus-bench</th><th>Languages</th><th>Share</th><th class=\"r\">silent miss</th><th class=\"r\">Change</th><th class=\"r\">LineOnly silent miss</th></tr></thead><tbody>",
([range(0; $hn) as $i | $h[$i] as $e | ($i > 0 and $new[$i] != $new[$i - 1]) as $cut | ($sm[$i] - (if $i > 0 then $sm[$i - 1] else $sm[$i] end)) as $d
   | "<tr><td><code>" + ($e.rivus | sha | .[0:12] | esc) + "</code></td><td><code>" + ($e.rivus_bench | sha | .[0:12] | esc) + "</code></td><td>" + ($e.langs | keys | join(", ") | esc) + "</td><td>" + band($e.total; "mini") + "</td><td class=\"r\">\($sm[$i])</td><td class=\"r " + (if $cut then "z" elif $d > 0 then "up" elif $d < 0 then "down" else "z" end) + "\">" + (if $cut then "counting changed" elif $d > 0 then "▲ +\($d)" elif $d < 0 then "▼ \($d)" else "±0" end) + "</td><td class=\"r\">" + mk($e.line_only; "silent_miss") + "</td></tr>"] | reverse | join("")),
"</tbody></table><p class=\"sub\">\"counting changed\": between the older lines, which counted implicit flows as silent misses, and the newer lines (from #776 on), which give implicit flows classes of their own. The way of counting silent miss differs, so no change is shown.</p></details></div>",
scale_section($h),
calls_section($cov; $h),
combos_section($cov; $h; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
programs_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
axes_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
codegen_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
std_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
"<h2 id=\"notes\">Notes on the measurement</h2><div class=\"trend\"><p><b>Approximated callee.</b> The output of rivus has no call graph, so the function that a row calls is read from the source code of the fixture. <code>x.m</code> is not resolved by the type of <code>x</code>; it is treated as all the methods named <code>m</code> in the fixture. The uncertainty of an unrelated method is counted as the uncertainty of the row, so silent miss comes out lower and leans to uncertain miss (Dart does not resolve callees, so it is out of scope). \"Rows that got an uncertainty because the callee was approximated\" above is the number of rows whose uncertainty goes away if the guess for <code>x.m</code> is wrong (rows that might lose it even if resolved exactly; the class is not changed, and the number is part of the class counts).</p><p><b>LineOnly.</b> Rows that match by line only, not by column (where the truth and rivus take the position differently). They are counted in the classes (silent miss, uncertain miss, control OK), so look at this column to tell a real miss from a row that only differs in how the position is taken. Older measurements lack this column, and show \"unknown\" (not 0).</p><p><b>flags.</b> The flow of values is measured with <code>rivus analyze \($cov.rivus_flags | join(" ") | esc)</code> (so that the sources and sinks are only those of the fixtures of rivus-bench; <code>-numeric-taint</code> is there because the flows of rivus-bench are checked with integer values). With the default flags the result may differ. The flags used are in <code>rivus_flags</code> of <a href=\"coverage.json\">coverage.json</a>.</p></div>",
"<h2 id=\"rows\">Table of rows</h2><p class=\"lead\">\($N) rows. The id of each row links to the row in rivus-bench (at the pinned commit).</p>",
"<div class=\"filters\" aria-label=\"Filters\"><fieldset><legend>Language</legend><input type=\"radio\" name=\"fl\" id=\"fl-all\" checked><label for=\"fl-all\">All</label>" + ([$langs[] | "<input type=\"radio\" name=\"fl\" id=\"fl-\(. | esc)\"><label for=\"fl-\(. | esc)\">\(. | esc)</label>"] | join("")) + "</fieldset>",
"<fieldset><legend>Class</legend><input type=\"radio\" name=\"fc\" id=\"fc-all\" checked><label for=\"fc-all\">All</label>" + ([sev[] | "<input type=\"radio\" name=\"fc\" id=\"fc-\(. | esc)\"><label for=\"fc-\(. | esc)\">\(names[.] | esc)</label>"] | join("")) + "</fieldset></div>",
"<table id=\"rows-table\"><thead><tr><th>Language</th><th>fixture</th><th>id</th><th>func</th><th>source</th><th>sink</th><th>flow</th><th>Class</th></tr></thead><tbody>",
($rows | sort_by([(.class as $c | sev | index($c)),.lang, .fixture, .id])[] | . as $r
  | "<tr data-lang=\"" + (.lang | esc) + "\" data-class=\"" + (.class | esc) + "\"><td data-l=\"Language\">" + (.lang | esc) + "</td><td data-l=\"fixture\">" + (.fixture | esc) + "</td><td data-l=\"id\"><a href=\"" + (link($r) | esc) + "\">" + (.id | esc) + "</a></td><td data-l=\"func\"><code>" + (.func | esc) + "</code></td><td data-l=\"source\"><code>" + (.source | esc) + "</code></td><td data-l=\"sink\"><code>" + (.sink | esc) + "</code></td><td data-l=\"flow\">" + (if .flow == "true" then "flows" else "<span class=\"flowno\">does not flow</span>" end) + (if .implicit == "true" then " (implicit)" else "" end) + "</td><td data-l=\"Class\" class=\"cls k k-" + (.class | esc) + "\">" + (.class | sw) + " <span style=\"color:var(--ink)\">" + (names[.class] // .class | esc) + "</span></td></tr>"),
"</tbody></table>",
"<footer>The table is ordered from the heaviest failure to the lightest. The data of this table is <a href=\"latest/rows.tsv\">latest/rows.tsv</a> and <a href=\"latest/summary.md\">latest/summary.md</a>.</footer>",
""
] | join("\n")) as $body
| ([$body | match("<h2 id=\"([^\"]+)\">([^<]*)</h2>"; "g") | .captures | "<li><a href=\"#" + .[0].string + "\">" + .[1].string + "</a></li>"] | join("")) as $toc
| "<!doctype html>
<html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><title>rivus: measuring the flow of values</title>
<link rel=\"stylesheet\" href=\"site.css\"><style>\($filter)</style></head><body><nav class=\"toc\" aria-label=\"Contents\"><ul>" + $toc + "</ul></nav><main>" + $body + "</main></body></html>"
