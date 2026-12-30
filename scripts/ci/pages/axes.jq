# The section "axes" of the page (included by index.jq): the axes of rivus-bench (axes/<lang>/fixtures/<axis>--<variant>: for each of int and string, a flow and its control that differs
# from it in one thing, and in some variants a second control), counted per language, axis and fixture by benchcmp axes. $cov.axes is {rivus_flags, languages, no_truth, axes: {<lang>: {<axis>: {pairs, distinguished, classes}}},
# fixtures: {<lang>: {<axis>--<variant>: {...}}}} (see pages-build.sh), or null for an artifact without it (then there is no section). A pair is distinguished when its flow is reported and no
# control of it is. The axes are not in history.jsonl: the page shows the latest commit only.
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
    "<table id=\"" + $id + "\"><thead><tr><th>Language</th><th>" + $lead + "</th><th class=\"r\" title=\"The number of pairs of a flow row and its controls\">Pairs</th><th class=\"r\" title=\"The number of pairs where the flow row is reported (match, match_caveat) and no control is (control_ok)\">Distinguished</th><th>Share</th>" + ([ax_classes[] | head(.)] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | ($cells[$l] // {}) as $c | ($l | ax_esc) as $le
        | ([$c | (if $id == "axes-fixtures" then ax_fixtures else ax_axes end) as $keys | $keys[] as $n | row($le; $n | ax_esc; $c[$n]; (if $n == $keys[0] then "first" else "" end))] | join(""))
          + row($le; "<b>Total</b>"; total($c); "sum")] | join(""))
    + "</tbody></table>";
  if $cov.axes == null then "" else
  $cov.axes as $a
  | (($a.axes // {}) | keys) as $fl
  | "<h2 id=\"axes\">axes (precision per axis)</h2><p class=\"lead\">An axis of rivus-bench (<code>axes/&lt;language&gt;/fixtures/&lt;axis&gt;--&lt;variant&gt;/</code>) takes out, one at a time, something that the flow of a value depends on. The first 8 axes are request (<code>ctx</code>), field (<code>field</code>), index or key (<code>index</code>), the receiver of a method (<code>recv</code>), where an object is created (<code>alloc</code>), overwrite (<code>overwrite</code>), branch (<code>branch</code>) and closure (<code>closure</code>); the tables below also list the axes added after them, by name. Each axis has variants (inside one function, across a call, or specific to that axis), and each variant has pairs of int and string. A pair is a flow row (<code>&lt;type&gt;--flow</code>) and a control (<code>&lt;type&gt;--ctrl</code>; some variants have a second one, <code>&lt;type&gt;--ctrl2</code>), and a control differs from the flow in one place only. A tool that only follows the value and does not handle the axis reports the control too, so how many pairs it could tell apart shows what the tool handles. These are not mixed with the tables above (the rows of <code>truth/</code>), combos or programs.</p>"
  + "<div class=\"trend\"><h3>By axis</h3><p class=\"sub\">Measured with <code>rivus analyze " + (($a.rivus_flags // []) | join(" ") | ax_esc) + "</code>. The class of each row: <a href=\"latest/axes/rows.tsv\">latest/axes/rows.tsv</a> · counts: <a href=\"latest/axes/axes.json\">latest/axes/axes.json</a></p>"
  + table("axes-axes"; "axis"; $a.axes; $fl)
  + "<p class=\"sub\">\"Pairs\" is the number of pairs of a flow row and its controls. \"Distinguished\" is the number of pairs where the flow row is reported (match, match_caveat) and no control is (control_ok). A pair that fails either way (the flow row is not reported, a control is reported, or a control has an uncertainty) is not counted. The marks of the columns are the classes of \"Totals by language\" above, from the heaviest failure to the lightest (the heaviest on the left). The red numbers are the silent miss and false positive columns, and the \"Distinguished\" numbers that are lower than \"Pairs\" (in rows with pairs that could not be told apart).</p>"
  + "<h3>By variant</h3>"
  + table("axes-fixtures"; "axis--variant"; $a.fixtures; $fl)
  + ($a.no_truth // [] | if length > 0 then "<p class=\"sub\">Languages with no truth yet: " + (join(", ") | ax_esc) + ".</p>" else "" end)
  + "</div>"
  end;
