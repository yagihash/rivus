# The section "codegen" of the page (included by index.jq): the codegen set of rivus-bench (codegen/<lang>/fixtures/<shape>--<mechanism>: a value that goes through code that a tool wrote
# (`go generate` output, a Dart part file, a Rust macro), a flow and its control that differ in one thing), counted per language, shape and fixture by benchcmp codegen. $cov.codegen is
# {rivus_flags, languages, no_truth, flow, calls: {<lang>: {total: {<count>:n}}}, shapes: {<lang>: {<shape>: {pairs, distinguished, classes}}}, fixtures: {<lang>: {<shape>--<mechanism>: {...}}}}
# (see pages-build.sh), or null for an artifact without it (then there is no section). A pair is distinguished when its flow is reported and its control is not. The codegen set is not in
# history.jsonl: the page shows the latest commit only.
# $sev, $names and $shapes come from index.jq (the order of the classes, their names, and their marks: "part", "ring" or "").
def cg_esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
def cg_n($t; $k): $t[$k] // 0;
def cg_cell($t; $k): "<td class=\"r" + (if cg_n($t; $k) == 0 then " z" elif $k == "silent_miss" or $k == "false_positive" then " ngr" else "" end) + "\">" + (cg_n($t; $k) | tostring) + "</td>";
# From the heaviest failure to the lightest (the order of the table of the flows).
def cg_classes: ["silent_miss", "false_positive", "uncertain_miss", "uncertain_false_positive", "match_caveat", "match", "control_ok"];
def cg_shapes: keys;
# the fixtures by name (shape--mechanism)
def cg_fixtures: keys;
def codegen_section($cov; $sev; $names; $shapes):
  def sw($c): "<span class=\"sw " + $shapes[$c] + "\" aria-hidden=\"true\"></span>";
  def head($c): "<th class=\"r k k-" + $c + "\" title=\"" + ($names[$c] | cg_esc) + "\">" + sw($c) + "</th>";
  def mini($t): "<div class=\"mini\" role=\"img\" aria-label=\"" + ([$sev[] | select(cg_n($t; .) > 0) | $names[.] + " " + (cg_n($t; .) | tostring)] | join(", ") | cg_esc) + "\">"
    + ([$sev[] | select(cg_n($t; .) > 0) | "<i class=\"k k-" + . + " " + $shapes[.] + "\" style=\"flex:" + (cg_n($t; .) | tostring) + " 1 0\"></i>"] | join("")) + "</div>";
  def row($lang; $name; $t; $cls): "<tr class=\"" + $cls + "\"><td>" + $lang + "</td><td>" + $name + "</td><td class=\"r\">" + ($t.pairs // 0 | tostring) + "</td><td class=\"r" + (if ($t.distinguished // 0) < ($t.pairs // 0) then " ngr" else "" end) + "\">" + ($t.distinguished // 0 | tostring) + "</td><td class=\"bar\">" + mini($t.classes // {}) + "</td>"
    + ([cg_classes[] as $k | cg_cell($t.classes // {}; $k)] | join("")) + "</tr>";
  def total($cells): [$cells[]] as $cs
    | {pairs: ([$cs[] | .pairs // 0] | add // 0), distinguished: ([$cs[] | .distinguished // 0] | add // 0),
       classes: ([$cs[] | (.classes // {}) | to_entries[]] | group_by(.key) | map({key: .[0].key, value: (map(.value) | add)}) | from_entries)};
  def table($id; $lead; $cells; $langs):
    "<table id=\"" + $id + "\"><thead><tr><th>言語</th><th>" + $lead + "</th><th class=\"r\" title=\"flow の行とその control の組の数\">組</th><th class=\"r\" title=\"flow の行が検出され(match・match_caveat)、control が検出されない(control_ok)組の数\">区別できた組</th><th>割合</th>" + ([cg_classes[] | head(.)] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | ($cells[$l] // {}) as $c | ($l | cg_esc) as $le
        | ([$c | (if $id == "codegen-fixtures" then cg_fixtures else cg_shapes end) as $keys | $keys[] as $n | row($le; $n | cg_esc; $c[$n]; (if $n == $keys[0] then "first" else "" end))] | join(""))
          + row($le; "<b>合計</b>"; total($c); "sum")] | join(""))
    + "</tbody></table>";
  def callrow($l; $t): "<tr><td>" + ($l | cg_esc) + "</td>" + ([("lines", "edge", "uncertain", "silent_miss", "implicit_edge", "implicit_uncertain", "implicit_no_edge", "extra") as $k | "<td class=\"r" + (if cg_n($t; $k) == 0 then " z" elif $k == "silent_miss" or $k == "extra" then " ngr" else "" end) + "\">" + (cg_n($t; $k) | tostring) + "</td>"] | join("")) + "</tr>";
  if $cov.codegen == null then "" else
  $cov.codegen as $a
  | (($a.shapes // {}) | keys) as $fl
  | "<h2 id=\"codegen\">codegen(生成コードとマクロ)</h2><p class=\"lead\">rivus-bench の codegen(<code>codegen/&lt;言語&gt;/fixtures/&lt;shape&gt;--&lt;mechanism&gt;/</code>)は、値がツールの書いたコード(<code>go generate</code> の出力、Dart の part ファイル、Rust のマクロ)を通る流れを、1 つずつ取り出したものです。shape は値の通り方、mechanism はコードを作る仕組みで、fixture ごとに int と string の組を持ちます。組は flow の行と control の行で、違いは 1 か所だけです。上の表や combos、programs、axes とは混ぜていません。</p>"
  + "<div class=\"trend\"><h3>shape ごと</h3><p class=\"sub\"><code>rivus analyze " + (($a.rivus_flags // []) | join(" ") | cg_esc) + "</code> で測っています。行ごとの分類: <a href=\"latest/codegen/rows.tsv\">latest/codegen/rows.tsv</a> · call の行: <a href=\"latest/codegen/calls.tsv\">latest/codegen/calls.tsv</a> · 数: <a href=\"latest/codegen/codegen.json\">latest/codegen/codegen.json</a></p>"
  + table("codegen-shapes"; "shape"; $a.shapes; $fl)
  + "<p class=\"sub\">「組」は flow の行と control の組の数、「区別できた組」は、flow の行が検出され(match・match_caveat)、control が検出されない(control_ok)組の数です。列の印は上の「言語ごとの集計」と同じ分類で、失敗の重い順(左ほど重い)です。赤い数字は、silent miss と false positive の列と、「組」より少ない「区別できた組」の数です。</p>"
  + "<h3>fixture ごと</h3>"
  + table("codegen-fixtures"; "shape--mechanism"; $a.fixtures; $fl)
  + "<h3>call</h3>"
  + "<table id=\"codegen-calls\"><thead><tr><th>言語</th><th class=\"r\">正解の行</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: edge なし</th><th class=\"r\">extra</th></tr></thead><tbody>"
  + ([($a.calls // {}) | to_entries[] | callrow(.key; .value.total // {})] | join(""))
  + "</tbody></table>"
  + ($a.no_truth // [] | if length > 0 then "<p class=\"sub\">まだ正解のない言語: " + (join(", ") | cg_esc) + "。</p>" else "" end)
  + "</div>"
  end;
