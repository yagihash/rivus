# The section "axes" of the page (included by index.jq): the axes of rivus-bench (axes/<lang>/fixtures/<axis>--<variant>: for each of int and string, a flow and its control that differs
# from it in one thing), counted per language, axis and fixture by benchcmp axes. $cov.axes is {rivus_flags, languages, no_truth, axes: {<lang>: {<axis>: {pairs, distinguished, classes}}},
# fixtures: {<lang>: {<axis>--<variant>: {...}}}} (see pages-build.sh), or null for an artifact without it (then there is no section). A pair is distinguished when its flow is reported and its
# control is not. The axes are not in history.jsonl: the page shows the latest commit only.
# $sev, $names and $shapes come from index.jq (the order of the classes, their names, and their marks: "part", "ring" or "").
def ax_esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
def ax_n($t; $k): $t[$k] // 0;
def ax_cell($t; $k): "<td class=\"r" + (if ax_n($t; $k) == 0 then " z" elif $k == "silent_miss" or $k == "false_positive" then " ngr" else "" end) + "\">" + (ax_n($t; $k) | tostring) + "</td>";
# From the heaviest failure to the lightest (the order of the table of the flows).
def ax_classes: ["silent_miss", "false_positive", "uncertain_miss", "uncertain_false_positive", "match_caveat", "match", "control_ok"];
def ax_axes: ["ctx", "field", "index", "recv", "alloc", "overwrite", "branch", "closure"] as $o | keys_unsorted as $k | ([$o[] | select(. as $a | $k | index($a))] + ([$k[] | select(. as $a | $o | index($a) | not)] | sort));
# the fixtures in the order of their axes, then by name
def ax_fixtures: ["ctx", "field", "index", "recv", "alloc", "overwrite", "branch", "closure"] as $o | keys | sort_by([(split("--")[0] as $a | ($o | index($a)) // 99), .]);
def axes_section($cov; $sev; $names; $shapes):
  def sw($c): "<span class=\"sw " + $shapes[$c] + "\" aria-hidden=\"true\"></span>";
  def head($c): "<th class=\"r k k-" + $c + "\" title=\"" + ($names[$c] | ax_esc) + "\">" + sw($c) + "</th>";
  def mini($t): "<div class=\"mini\" role=\"img\" aria-label=\"" + ([$sev[] | select(ax_n($t; .) > 0) | $names[.] + " " + (ax_n($t; .) | tostring)] | join(", ") | ax_esc) + "\">"
    + ([$sev[] | select(ax_n($t; .) > 0) | "<i class=\"k k-" + . + " " + $shapes[.] + "\" style=\"flex:" + (ax_n($t; .) | tostring) + " 1 0\"></i>"] | join("")) + "</div>";
  def row($lang; $name; $t; $cls): "<tr class=\"" + $cls + "\"><td>" + $lang + "</td><td>" + $name + "</td><td class=\"r\">" + ($t.pairs // 0 | tostring) + "</td><td class=\"r" + (if ($t.distinguished // 0) < ($t.pairs // 0) then " ngr" else "" end) + "\">" + ($t.distinguished // 0 | tostring) + "</td><td class=\"bar\">" + mini($t.classes // {}) + "</td>"
    + ([ax_classes[] as $k | ax_cell($t.classes // {}; $k)] | join("")) + "</tr>";
  def total($cells): [$cells[]] as $cs
    | {pairs: ([$cs[] | .pairs // 0] | add // 0), distinguished: ([$cs[] | .distinguished // 0] | add // 0),
       classes: ([$cs[] | (.classes // {}) | to_entries[]] | group_by(.key) | map({key: .[0].key, value: (map(.value) | add)}) | from_entries)};
  def table($id; $lead; $cells; $langs):
    "<table id=\"" + $id + "\"><thead><tr><th>言語</th><th>" + $lead + "</th><th class=\"r\" title=\"flow の行とその control の組の数\">組</th><th class=\"r\" title=\"flow の行が検出され(match・match_caveat)、control が検出されない(control_ok)組の数\">区別できた組</th><th>割合</th>" + ([ax_classes[] | head(.)] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | ($cells[$l] // {}) as $c | ($l | ax_esc) as $le
        | ([$c | (if $id == "axes-fixtures" then ax_fixtures else ax_axes end) as $keys | $keys[] as $n | row($le; $n | ax_esc; $c[$n]; (if $n == $keys[0] then "first" else "" end))] | join(""))
          + row($le; "<b>合計</b>"; total($c); "sum")] | join(""))
    + "</tbody></table>";
  if $cov.axes == null then "" else
  $cov.axes as $a
  | (($a.axes // {}) | keys) as $fl
  | "<h2 id=\"axes\">axes(axis ごとの精度)</h2><p class=\"lead\">rivus-bench の axis(<code>axes/&lt;言語&gt;/fixtures/&lt;axis&gt;--&lt;variant&gt;/</code>)は、値の流れが何に左右されるかを 1 つずつ取り出したものです。axis は 8 つで、request(<code>ctx</code>)、field(<code>field</code>)、添字やキー(<code>index</code>)、method の receiver(<code>recv</code>)、object の生成場所(<code>alloc</code>)、上書き(<code>overwrite</code>)、branch(<code>branch</code>)、closure(<code>closure</code>)です。各 axis に variant(1 つの関数の中、call をまたぐ、その axis に固有のもの)があり、variant ごとに int と string の組を持ちます。組は flow の行(<code>&lt;型&gt;--flow</code>)と control(<code>&lt;型&gt;--ctrl</code>)で、違いは 1 か所だけです。値を追うだけでその axis を扱わない道具は、control も報告します。そのため、組をどれだけ区別できたかで、道具が何を扱うかが分かります。上の表(<code>truth/</code> の行)や combos、programs とは混ぜていません。</p>"
  + "<div class=\"trend\"><h3>axis ごと</h3><p class=\"sub\"><code>rivus analyze " + (($a.rivus_flags // []) | join(" ") | ax_esc) + "</code> で測っています。行ごとの分類: <a href=\"latest/axes/rows.tsv\">latest/axes/rows.tsv</a> · 数: <a href=\"latest/axes/axes.json\">latest/axes/axes.json</a></p>"
  + table("axes-axes"; "axis"; $a.axes; $fl)
  + "<p class=\"sub\">「組」は flow の行と control の組の数、「区別できた組」は、flow の行が検出され(match・match_caveat)、control が検出されない(control_ok)組の数です。どちらかが違う組(flow の行が検出されない、control を報告した、control に uncertainty が付いた)は数えません。列の印は上の「言語ごとの集計」と同じ分類で、失敗の重い順(左ほど重い)です。赤い数字は、silent miss と false positive の列と、「組」より少ない「区別できた組」の数(区別できなかった組がある行のもの)です。</p>"
  + "<h3>variant ごと</h3>"
  + table("axes-fixtures"; "axis--variant"; $a.fixtures; $fl)
  + ($a.no_truth // [] | if length > 0 then "<p class=\"sub\">まだ正解のない言語: " + (join(", ") | ax_esc) + "。</p>" else "" end)
  + "</div>"
  end;
