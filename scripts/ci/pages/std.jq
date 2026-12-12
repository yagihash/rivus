# The section "標準ライブラリ" of the page (included by index.jq): the standard-library functions of rivus-bench (stdlib/<lang>/<kind>: one call of one std function and nothing else),
# counted per language, kind and carry by benchcmp std. $cov.std is {rivus_flags, languages, no_truth, flow: {<lang>: {kinds: {<kind>: {total: {rows, classes}, carries: {<carry>: {rows, classes}}}},
# total: {total, carries}}}} (see pages-build.sh), or null for an artifact without it (then there is no section). A language with no ground truth is in no_truth and has no row: a language that
# comes later (Dart, Rust) adds rows to the same table. The std functions are not in history.jsonl: the page shows the latest commit only.
# $sev, $names and $shapes come from index.jq (the order of the classes, their names, and their marks: "part", "ring" or "").
def sd_esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
def sd_n($t; $k): $t[$k] // 0;
def sd_cell($t; $k): "<td class=\"r" + (if sd_n($t; $k) == 0 then " z" elif $k == "silent_miss" or $k == "false_positive" then " ngr" else "" end) + "\">" + (sd_n($t; $k) | tostring) + "</td>";
# From the heaviest failure to the lightest (the order of the table of the flows).
def sd_classes: ["silent_miss", "false_positive", "uncertain_miss", "uncertain_false_positive", "match_caveat", "match", "control_ok"];
def sd_carries: ["whole", "part", "derived", "none"] as $o | keys_unsorted as $k | ([$o[] | select(. as $c | $k | index($c))] + ([$k[] | select(. as $c | $o | index($c) | not)] | sort));
def std_section($cov; $sev; $names; $shapes):
  def sw($c): "<span class=\"sw " + $shapes[$c] + "\" aria-hidden=\"true\"></span>";
  def head($c): "<th class=\"r k k-" + $c + "\" title=\"" + ($names[$c] | sd_esc) + "\">" + sw($c) + "</th>";
  def mini($t): "<div class=\"mini\" role=\"img\" aria-label=\"" + ([$sev[] | select(sd_n($t; .) > 0) | $names[.] + " " + (sd_n($t; .) | tostring)] | join(", ") | sd_esc) + "\">"
    + ([$sev[] | select(sd_n($t; .) > 0) | "<i class=\"k k-" + . + " " + $shapes[.] + "\" style=\"flex:" + (sd_n($t; .) | tostring) + " 1 0\"></i>"] | join("")) + "</div>";
  def row($lang; $kind; $carry; $t; $cls): "<tr class=\"" + $cls + "\"><td>" + $lang + "</td><td>" + $kind + "</td><td>" + $carry + "</td><td class=\"r\">" + ($t.rows // 0 | tostring) + "</td><td class=\"bar\">" + mini($t.classes // {}) + "</td>"
    + ([sd_classes[] as $k | sd_cell($t.classes // {}; $k)] | join("")) + "</tr>";
  if $cov.std == null then "" else
  $cov.std as $s
  | (($s.flow // {}) | keys) as $fl
  | "<h2 id=\"std\">std(標準ライブラリの関数ごと)</h2><p class=\"lead\">rivus-bench の <code>stdlib/&lt;言語&gt;/&lt;kind&gt;/</code> は、標準ライブラリの関数を 1 回呼ぶだけの program です(kind: <code>strings</code>、<code>format</code>、<code>encoding</code>、<code>errors</code>、<code>collections</code>)。rivus の model(標準ライブラリの summary)が、実際の関数の振る舞いどおりに値を運ぶかを測ります。正解は実行で決めたもので、<code>carry</code> は、sink に何が届くかです: <code>whole</code>(元の文字列そのまま)、<code>part</code>(一部)、<code>derived</code>(長さや位置のような整数。flow として数えます)、<code>none</code>(何も届かない。control)。言語 × kind × carry ごとに数えています。上の表や combos、programs とは混ぜていません。</p>"
  + "<div class=\"trend\"><h3>値の流れ</h3><p class=\"sub\"><code>rivus analyze " + (($s.rivus_flags // []) | join(" ") | sd_esc) + "</code> で測っています。行ごとの分類(関数名つき): <a href=\"latest/std/rows.tsv\">latest/std/rows.tsv</a> · 数: <a href=\"latest/std/std.json\">latest/std/std.json</a></p>"
  + "<table id=\"std-flow\"><thead><tr><th>言語</th><th>kind</th><th>carry</th><th class=\"r\">行</th><th>割合</th>" + ([sd_classes[] | head(.)] | join("")) + "</tr></thead><tbody>"
  + ([$fl[] as $l | $s.flow[$l] as $f | ($l | sd_esc) as $le
      | ([($f.kinds // {}) as $fk | $fk | keys[] as $k | ($fk[$k].carries // {}) as $c | $c | sd_carries[] as $x | row($le; $k | sd_esc; $x | sd_esc; $c[$x]; (if $x == ($c | sd_carries | first) then "first" else "" end))] | join(""))
        + ([($f.total.carries // {}) as $c | $c | sd_carries[] as $x | row($le; "<b>合計</b>"; $x | sd_esc; $c[$x]; (if $x == ($c | sd_carries | first) then "sumfirst" else "sum" end))] | join(""))] | join(""))
  + "</tbody></table>"
  + "<p class=\"sub\">列の印は上の「言語ごとの集計」と同じ分類で、失敗の重い順(左ほど重い)です。赤い数字は、silent miss(届く値を見落とした)と、false positive(<code>none</code> の行で届くと報告した)です。<code>none</code> の行は届かない control なので、<code>false_positive</code>、<code>uncertain_false_positive</code>、<code>control_ok</code> に分かれ、それ以外の carry の行は、届く側の分類に分かれます。<code>none_value_dependent</code> は、<code>none</code> のうち、届くかどうかが source の値で決まる行(<code>int.tryParse(s) ?? 0</code> のように、数字を渡せば届く行)です。静的な解析では本物の <code>none</code> と見分けられないので、別に数えています。</p>"
  + ($s.no_truth // [] | if length > 0 then "<p class=\"sub\">まだ正解のない言語: " + (join(", ") | sd_esc) + "。</p>" else "" end)
  + "</div>"
  end;
