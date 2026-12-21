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
    "<table id=\"" + $id + "\"><thead><tr><th>Language</th><th>" + $lead + "</th><th class=\"r\" title=\"The number of pairs of a flow row and its control\">Pairs</th><th class=\"r\" title=\"The number of pairs where the flow row is reported (match, match_caveat) and the control is not (control_ok)\">Distinguished</th><th>Share</th>" + ([cg_classes[] | head(.)] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | ($cells[$l] // {}) as $c | ($l | cg_esc) as $le
        | ([$c | (if $id == "codegen-fixtures" then cg_fixtures else cg_shapes end) as $keys | $keys[] as $n | row($le; $n | cg_esc; $c[$n]; (if $n == $keys[0] then "first" else "" end))] | join(""))
          + row($le; "<b>Total</b>"; total($c); "sum")] | join(""))
    + "</tbody></table>";
  def callrow($l; $t): "<tr><td>" + ($l | cg_esc) + "</td>" + ([("lines", "edge", "uncertain", "silent_miss", "implicit_edge", "implicit_uncertain", "implicit_no_edge", "extra") as $k | "<td class=\"r" + (if cg_n($t; $k) == 0 then " z" elif $k == "silent_miss" or $k == "extra" then " ngr" else "" end) + "\">" + (cg_n($t; $k) | tostring) + "</td>"] | join("")) + "</tr>";
  if $cov.codegen == null then "" else
  $cov.codegen as $a
  | (($a.shapes // {}) | keys) as $fl
  | "<h2 id=\"codegen\">codegen (generated code and macros)</h2><p class=\"lead\">The codegen set of rivus-bench (<code>codegen/&lt;language&gt;/fixtures/&lt;shape&gt;--&lt;mechanism&gt;/</code>) takes out, one at a time, flows where a value goes through code that a tool wrote (the output of <code>go generate</code>, a Dart part file, a Rust macro). The shape is how the value passes, the mechanism is how the code is made, and each fixture has pairs of int and string. A pair is a flow row and a control row, and they differ in one place only. These are not mixed with the tables above, combos, programs or axes.</p>"
  + "<div class=\"trend\"><h3>By shape</h3><p class=\"sub\">Measured with <code>rivus analyze " + (($a.rivus_flags // []) | join(" ") | cg_esc) + "</code>. The class of each row: <a href=\"latest/codegen/rows.tsv\">latest/codegen/rows.tsv</a> · the rows of calls: <a href=\"latest/codegen/calls.tsv\">latest/codegen/calls.tsv</a> · counts: <a href=\"latest/codegen/codegen.json\">latest/codegen/codegen.json</a></p>"
  + table("codegen-shapes"; "shape"; $a.shapes; $fl)
  + "<p class=\"sub\">\"Pairs\" is the number of pairs of a flow row and its control. \"Distinguished\" is the number of pairs where the flow row is reported (match, match_caveat) and the control is not (control_ok). The marks of the columns are the classes of \"Totals by language\" above, from the heaviest failure to the lightest (the heaviest on the left). The red numbers are the silent miss and false positive columns, and the \"Distinguished\" numbers that are lower than \"Pairs\".</p>"
  + "<h3>By fixture</h3>"
  + table("codegen-fixtures"; "shape--mechanism"; $a.fixtures; $fl)
  + "<h3>call</h3>"
  + "<table id=\"codegen-calls\"><thead><tr><th>Language</th><th class=\"r\">Truth rows</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: no edge</th><th class=\"r\">extra</th></tr></thead><tbody>"
  + ([($a.calls // {}) | to_entries[] | callrow(.key; .value.total // {})] | join(""))
  + "</tbody></table>"
  + ($a.no_truth // [] | if length > 0 then "<p class=\"sub\">Languages with no truth yet: " + (join(", ") | cg_esc) + ".</p>" else "" end)
  + "</div>"
  end;
