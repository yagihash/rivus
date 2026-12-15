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
# the English one of rows.tsv and coverage.json, and the same everywhere on the page (legend, filter, aria-label, title, table). Other fixed words: 数え方変更 (the point where
# silent miss was counted another way), 仕事量(stats) (the numbers of rivus's stats), N を倍にしたときの増え方 (the ratio of two runs of scale), LineOnly (a row that matches by line only).
def names: {match: "match", match_caveat: "match(caveat つき)", silent_miss: "silent miss", uncertain_miss: "uncertain miss",
            false_positive: "false positive", uncertain_false_positive: "uncertain false positive", control_ok: "control OK", implicit_reported: "implicit flow: 検出あり", implicit_not_reported: "implicit flow: 検出なし"};
# The meaning of a class (the title of an item of the legend). This is the one place that says what a class means.
def descs: {match: "値が流れる行で、rivus が検出した", match_caveat: "値が流れる行で、rivus が検出したが、caveat が付いた", silent_miss: "値が流れる行で、検出されず、uncertainty も付かなかった", uncertain_miss: "値が流れる行で、検出されず、uncertainty が付いた",
            false_positive: "値が流れない行で、rivus が検出した", uncertain_false_positive: "値が流れない行で、rivus が検出し、uncertainty が付いた", control_ok: "値が流れない行で、検出なし", implicit_reported: "implicit flow の行で、rivus が検出した", implicit_not_reported: "implicit flow の行で、rivus が検出しなかった"};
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
def mk($t; $c): if $t == null then "不明" else ($t[$c] // 0 | tostring) end;
def marks($v): "<p class=\"sub\">LineOnly(列が合わず行だけ合う行): silent miss " + mk($v.line_only; "silent_miss") + " · uncertain miss " + mk($v.line_only; "uncertain_miss") + " · control OK " + mk($v.line_only; "control_ok") + " · implicit flow 検出なし " + mk($v.line_only; "implicit_not_reported") + "<br>callee を近似したために uncertainty が付いた行: match(caveat つき) " + mk($v.approx; "match_caveat") + " · uncertain miss " + mk($v.approx; "uncertain_miss") + " · uncertain false positive " + mk($v.approx; "uncertain_false_positive") + "</p>";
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
# The segments of the trend that cross a change of the way of counting (a line that is the first after it): see 数え方変更 in the table. Positions in $K.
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
"<header><h1>rivus: 値の流れの計測</h1><p class=\"lead\">rivus が、値の流れを正しく扱えているかの計測です。rivus-bench の fixture(正解つき)を rivus に読ませ、行ごとに、正解と rivus の出力を突き合わせた結果を出しています。</p>
<div class=\"meta\"><span>rivus <b class=\"mono\">\($cov.rivus | esc)</b></span><span>rivus-bench <b class=\"mono\">\($cov.rivus_bench | esc)</b></span><span>機械向け: <a href=\"coverage.json\">coverage.json</a> · <a href=\"history.jsonl\">history.jsonl</a> · <a href=\"latest/rows.tsv\">rows.tsv</a></span></div></header>",
"<section class=\"hero\" aria-label=\"silent miss\"><span class=\"num\">\($T.silent_miss // 0)</span><div class=\"what\"><strong>silent miss</strong>値が流れているのに、検出もされず、uncertainty も付かなかった行です。いちばん減らしたい数字です。<div class=\"sub\">値が流れる \(flowing($T)) 行のうち \(pct($T.silent_miss // 0; flowing($T)))(全 \($N) 行)</div><div class=\"sub\">うち LineOnly(列が合わず行だけ合う行) \(mk($cov.line_only; "silent_miss")) 行。下の「計測の注意」を見てください。</div></div></section>",
"<h2 id=\"langs\">言語ごとの集計</h2>
<p class=\"lead\">帯の長さは行の割合です。分類は失敗の重い順(左ほど重い)で、色のほかに、形(四角は miss、三角は false positive、丸は正しい結果)と、斜線(uncertainty か caveat が付いたもの)でも見分けられます。各分類の意味は、凡例の項目にカーソルを置くと出ます。</p>
<div class=\"cards\">",
($cov.langs | to_entries[] | . as $l |
  "<section class=\"card\" id=\"lang-\($l.key | esc)\"><div class=\"top\"><h3>\($l.key | esc)</h3><span class=\"big\">\(total($l.value.total)) 行 · silent miss \($l.value.total.silent_miss // 0)</span></div>",
  band($l.value.total; "band"), list($l.value.total), marks($l.value),
  "<details><summary>kind ごと(\($l.value.kinds | length))</summary><table class=\"kinds\"><thead><tr><th>kind</th>" + ([sev[] | "<th class=\"r k k-" + . + "\" title=\"" + (names[.] | esc) + "\">" + sw + "</th>"] | join("")) + "</tr></thead><tbody>",
  ($l.value.kinds | to_entries[] | "<tr><td>" + (.key | esc) + "</td>" + ([sev[] as $c | "<td class=\"r" + (if (.value[$c] // 0) == 0 then " z" else "" end) + "\">" + (.value[$c] // 0 | tostring) + "</td>"] | join("")) + "</tr>"),
  "</tbody></table></details></section>"),
"</div>",
(if $cov.default_flags == null then empty else
  $cov.default_flags as $d
  | "<h2 id=\"default-flags\">既定の flag(文字列の行)</h2><p class=\"lead\">上の表は <code>-numeric-taint</code> を付けて測っています。この表は、<code>rivus analyze \($d.rivus_flags | join(" ") | esc)</code> のように、<code>-numeric-taint</code> を付けずに測った、<code>type: string</code> の行だけの表です(整数の行は、既定の flag では値を追わないので、対象外で、数えていません)。行ごとの分類は <a href=\"latest/default/rows.tsv\">latest/default/rows.tsv</a> にあります。</p>",
    "<table><thead><tr><th>言語</th><th class=\"r\">行</th>" + ([sev[] | "<th class=\"r k k-" + . + "\" title=\"" + (names[.] | esc) + "\">" + sw + "</th>"] | join("")) + "</tr></thead><tbody>",
    ($d.langs | to_entries[] | "<tr><td>" + (.key | esc) + "</td><td class=\"r\">" + (total(.value.total) | tostring) + "</td>" + ([sev[] as $c | "<td class=\"r" + (if (.value.total[$c] // 0) == 0 then " z" else "" end) + "\">" + (.value.total[$c] // 0 | tostring) + "</td>"] | join("")) + "</tr>"),
    "<tr><td><b>合計</b></td><td class=\"r\">" + (total($d.total) | tostring) + "</td>" + ([sev[] as $c | "<td class=\"r\">" + ($d.total[$c] // 0 | tostring) + "</td>"] | join("")) + "</tr></tbody></table>"
end),
"<h2 id=\"trend\">推移</h2><div class=\"trend\"><p class=\"sub\">silent miss の数が前のコミットから変わったコミットだけを描いています(右が新しい。最初と最新は必ず描きます。全 \($hn) コミットのうち \($kn) 点。全部の履歴は <a href=\"history.jsonl\">history.jsonl</a> にあります)。縦の点線は、rivus-bench のコミットが変わった所です(正解が増えるので、数が跳ぶことがあります)。下がるほどよい。</p>",
"<div class=\"tg\"><div class=\"yc\"><div class=\"in\">" + ([$ticks[] | "<span style=\"top:\(pyp(.))%\">\(.)</span>"] | join("")) + "</div></div>",
"<div class=\"pc\"><div class=\"in\"><svg viewBox=\"0 0 1000 100\" preserveAspectRatio=\"none\" role=\"img\" aria-label=\"silent miss の推移(数が変わった点のみ): " + ([$kv[] | tostring] | join(", ") | esc) + "\">" + ([$ticks[] | "<line class=\"ax\" x1=\"0\" y1=\"\(py(.))\" x2=\"1000\" y2=\"\(py(.))\"/>"] | join("")),
([$bench[] | "<g class=\"bn\"><line class=\"hit\" x1=\"\(px(.))\" y1=\"0\" x2=\"\(px(.))\" y2=\"100\"/><line class=\"ln bench\" x1=\"\(px(.))\" y1=\"0\" x2=\"\(px(.))\" y2=\"100\"/><title>rivus-bench " + ($h[$K[.]].rivus_bench | sha | .[0:7] | esc) + "</title></g>"] | join("")),
(if $kn > 1 then
    ([0] + $cuts) as $b | ($cuts + [$kn]) as $e
    | ([range(0; $b | length) as $k | [range($b[$k]; $e[$k])] | select(length > 1) | "<polyline class=\"ln\" points=\"" + (. as $L | ([$L[0] | "\(px(.)),\(py($kv[.]))"] + [$L[1:][] | "\(px(.)),\(py($kv[. - 1])) \(px(.)),\(py($kv[.]))"]) | join(" ")) + "\"/>"] | join(""))
    + ([$cuts[] | "<line class=\"ln cut\" x1=\"\(px(. - 1))\" y1=\"\(py($kv[. - 1]))\" x2=\"\(px(.))\" y2=\"\(py($kv[.]))\"><title>数え方変更</title></line>"] | join(""))
  else "" end),
([range(0; $kn) as $j | "<line class=\"dot\" x1=\"\(px($j))\" y1=\"\(py($kv[$j]))\" x2=\"\(px($j))\" y2=\"\(py($kv[$j]))\"><title>" + ($h[$K[$j]].rivus | sha | .[0:7] | esc) + ": " + ($kv[$j] | tostring) + "</title></line>"] | join("")),
"</svg>",
# The label of a cut is drawn only where the segment is wide enough for it (the line has the same words as its <title>); the one at the latest point ends at the point, so that it does not stick out of the right edge, and sits above the higher of its two points (site.css lifts it above the .lab of the point before), so that it does not cover that .lab.
([$cuts[] | select(pxp(.) - pxp(. - 1) >= 8) | (. == $kn - 1) as $last | "<span class=\"cutlab" + (if $last then " end" else "" end) + "\" style=\"left:\(if $last then pxp(.) else (pxp(. - 1) + pxp(.)) / 2 end)%;top:\(if $last then ([py($kv[. - 1]), py($kv[.])] | min) else (py($kv[. - 1]) + py($kv[.])) / 2 end)%\">数え方変更</span>"] | join("")),
([range(0; $kn - 1) as $j | select($kn <= 40 or $j == 0) | "<span class=\"lab\" style=\"left:\(pxp($j))%;top:\(pyp($kv[$j]))%\">\($kv[$j])</span>"] | join("")),
"<span class=\"xl s\">" + ($h[0].rivus | sha | .[0:7] | esc) + "</span>",
(if $kn > 1 then "<span class=\"xl e\">" + ($h[-1].rivus | sha | .[0:7] | esc) + "</span>" else "" end),
"</div></div><div class=\"lc\"><div class=\"in\"><span class=\"now\" style=\"top:\(pyp($kv[-1]))%\">\($kv[-1])</span></div></div></div>",
"<details><summary>コミットごとの内訳(\($hn))</summary><table><thead><tr><th>rivus</th><th>rivus-bench</th><th>言語</th><th>割合</th><th class=\"r\">silent miss</th><th class=\"r\">増減</th><th class=\"r\">LineOnly の silent miss</th></tr></thead><tbody>",
([range(0; $hn) as $i | $h[$i] as $e | ($i > 0 and $new[$i] != $new[$i - 1]) as $cut | ($sm[$i] - (if $i > 0 then $sm[$i - 1] else $sm[$i] end)) as $d
   | "<tr><td><code>" + ($e.rivus | sha | .[0:12] | esc) + "</code></td><td><code>" + ($e.rivus_bench | sha | .[0:12] | esc) + "</code></td><td>" + ($e.langs | keys | join(", ") | esc) + "</td><td>" + band($e.total; "mini") + "</td><td class=\"r\">\($sm[$i])</td><td class=\"r " + (if $cut then "z" elif $d > 0 then "up" elif $d < 0 then "down" else "z" end) + "\">" + (if $cut then "数え方変更" elif $d > 0 then "▲ +\($d)" elif $d < 0 then "▼ \($d)" else "±0" end) + "</td><td class=\"r\">" + mk($e.line_only; "silent_miss") + "</td></tr>"] | reverse | join("")),
"</tbody></table><p class=\"sub\">「数え方変更」: implicit flow を silent miss に数えていた古い行と、implicit flow を別の分類にした新しい行(#776 以降)の間です。silent miss の数え方が違うので、増減は出していません。</p></details></div>",
scale_section($h),
calls_section($cov; $h),
combos_section($cov; $h; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
programs_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
axes_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
codegen_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
std_section($cov; sev; names; ([sev[] | {key: ., value: shape}] | from_entries)),
"<h2 id=\"notes\">計測の注意</h2><div class=\"trend\"><p><b>callee の近似。</b>rivus の出力に call graph はないので、行が呼ぶ関数は、fixture のソースコードから読んでいます。<code>x.m</code> は、<code>x</code> の型を解かず、fixture の中の <code>m</code> という名前の全部のメソッドとして扱います。関係のないメソッドの uncertainty も、その行の uncertainty に数えるので、silent miss は少なめに出て、uncertain miss に寄ります(Dart は callee を解かないので、対象外)。上の「callee を近似したために uncertainty が付いた行」は、<code>x.m</code> の推測を外すと uncertainty がなくなる行の数です(正確に解いても、なくなるかもしれない行。分類は変えず、内数です)。</p><p><b>LineOnly。</b>列が合わず、行だけ合う行です(位置の取り方が、正解と rivus で違う所)。分類(silent miss、uncertain miss、control OK)には含めて数えているので、本当の miss と、位置の取り方が違うだけの行は、この欄で分けて見てください。古い測定にはこの欄がなく、「不明」と出します(0 ではありません)。</p><p><b>flag。</b>値の流れは、<code>rivus analyze \($cov.rivus_flags | join(" ") | esc)</code> を付けて測っています(source と sink は、rivus-bench の fixture のものだけにするため。<code>-numeric-taint</code> は、rivus-bench の値の流れが、整数の値で確かめる作りのためです)。既定の flag では、結果が違うことがあります。測ったときの flag は、<a href=\"coverage.json\">coverage.json</a> の <code>rivus_flags</code> にあります。</p></div>",
"<h2 id=\"rows\">行ごとの表</h2><p class=\"lead\">\($N) 行。各行の id は、rivus-bench の該当の行(固定したコミット)へのリンクです。</p>",
"<div class=\"filters\" aria-label=\"絞り込み\"><fieldset><legend>言語</legend><input type=\"radio\" name=\"fl\" id=\"fl-all\" checked><label for=\"fl-all\">すべて</label>" + ([$langs[] | "<input type=\"radio\" name=\"fl\" id=\"fl-\(. | esc)\"><label for=\"fl-\(. | esc)\">\(. | esc)</label>"] | join("")) + "</fieldset>",
"<fieldset><legend>分類</legend><input type=\"radio\" name=\"fc\" id=\"fc-all\" checked><label for=\"fc-all\">すべて</label>" + ([sev[] | "<input type=\"radio\" name=\"fc\" id=\"fc-\(. | esc)\"><label for=\"fc-\(. | esc)\">\(names[.] | esc)</label>"] | join("")) + "</fieldset></div>",
"<table id=\"rows-table\"><thead><tr><th>言語</th><th>fixture</th><th>id</th><th>func</th><th>source</th><th>sink</th><th>flow</th><th>分類</th></tr></thead><tbody>",
($rows | sort_by([(.class as $c | sev | index($c)),.lang, .fixture, .id])[] | . as $r
  | "<tr data-lang=\"" + (.lang | esc) + "\" data-class=\"" + (.class | esc) + "\"><td data-l=\"言語\">" + (.lang | esc) + "</td><td data-l=\"fixture\">" + (.fixture | esc) + "</td><td data-l=\"id\"><a href=\"" + (link($r) | esc) + "\">" + (.id | esc) + "</a></td><td data-l=\"func\"><code>" + (.func | esc) + "</code></td><td data-l=\"source\"><code>" + (.source | esc) + "</code></td><td data-l=\"sink\"><code>" + (.sink | esc) + "</code></td><td data-l=\"flow\">" + (if .flow == "true" then "流れる" else "<span class=\"flowno\">流れない</span>" end) + (if .implicit == "true" then " (implicit)" else "" end) + "</td><td data-l=\"分類\" class=\"cls k k-" + (.class | esc) + "\">" + (.class | sw) + " <span style=\"color:var(--ink)\">" + (names[.class] // .class | esc) + "</span></td></tr>"),
"</tbody></table>",
"<footer>表は失敗の重い順に並べています。この表の元のデータは <a href=\"latest/rows.tsv\">latest/rows.tsv</a> と <a href=\"latest/summary.md\">latest/summary.md</a> です。</footer>",
""
] | join("\n")) as $body
| ([$body | match("<h2 id=\"([^\"]+)\">([^<]*)</h2>"; "g") | .captures | "<li><a href=\"#" + .[0].string + "\">" + .[1].string + "</a></li>"] | join("")) as $toc
| "<!doctype html>
<html lang=\"ja\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><title>rivus: 値の流れの計測</title>
<link rel=\"stylesheet\" href=\"site.css\"><style>\($filter)</style></head><body><nav class=\"toc\" aria-label=\"目次\"><ul>" + $toc + "</ul></nav><main>" + $body + "</main></body></html>"
