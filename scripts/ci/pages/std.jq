# The section "std" of the page (included by index.jq): the standard-library functions of rivus-bench (stdlib/<lang>/<kind>: one call of one std function and nothing else),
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
  | "<h2 id=\"std\">std (per function of the standard library)</h2><p class=\"lead\"><code>stdlib/&lt;language&gt;/&lt;kind&gt;/</code> of rivus-bench holds programs that call one function of the standard library once (kind: <code>strings</code>, <code>format</code>, <code>encoding</code>, <code>errors</code>, <code>collections</code>). This measures whether the models of rivus (the summaries of the standard library) carry a value as the real function does. The truth is decided by running the function, and <code>carry</code> is what reaches the sink: <code>whole</code> (the original string as it is), <code>part</code> (a part of it), <code>derived</code> (an integer such as a length or a position; counted as a flow), <code>none</code> (nothing reaches it; a control). The counts are per language × kind × carry, and are not mixed with the tables above, combos or programs.</p>"
  + "<div class=\"trend\"><h3>Flow of values</h3><p class=\"sub\">Measured with <code>rivus analyze " + (($s.rivus_flags // []) | join(" ") | sd_esc) + "</code>. The class of each row (with the function name): <a href=\"latest/std/rows.tsv\">latest/std/rows.tsv</a> · counts: <a href=\"latest/std/std.json\">latest/std/std.json</a></p>"
  + "<table id=\"std-flow\"><thead><tr><th>Language</th><th>kind</th><th>carry</th><th class=\"r\">Rows</th><th>Share</th>" + ([sd_classes[] | head(.)] | join("")) + "</tr></thead><tbody>"
  + ([$fl[] as $l | $s.flow[$l] as $f | ($l | sd_esc) as $le
      | ([($f.kinds // {}) as $fk | $fk | keys[] as $k | ($fk[$k].carries // {}) as $c | $c | sd_carries[] as $x | row($le; $k | sd_esc; $x | sd_esc; $c[$x]; (if $x == ($c | sd_carries | first) then "first" else "" end))] | join(""))
        + ([($f.total.carries // {}) as $c | $c | sd_carries[] as $x | row($le; "<b>Total</b>"; $x | sd_esc; $c[$x]; (if $x == ($c | sd_carries | first) then "sumfirst" else "sum" end))] | join(""))] | join(""))
  + "</tbody></table>"
  + "<p class=\"sub\">The marks of the columns are the classes of \"Totals by language\" above, from the heaviest failure to the lightest (the heaviest on the left). The red numbers are silent miss (a value that reaches the sink was missed) and false positive (a row of <code>none</code> that was reported as reaching). A row of <code>none</code> is a control that nothing reaches, so it falls into <code>false_positive</code>, <code>uncertain_false_positive</code> or <code>control_ok</code>; the rows of the other carries fall into the classes of the side where a value reaches. <code>none_value_dependent</code> is the rows of <code>none</code> where whether the value reaches is decided by the value of the source (as in <code>int.tryParse(s) ?? 0</code>, which reaches when a number is passed). Static analysis cannot tell them from a real <code>none</code>, so they are counted apart.</p>"
  + ($s.no_truth // [] | if length > 0 then "<p class=\"sub\">Languages with no truth yet: " + (join(", ") | sd_esc) + ".</p>" else "" end)
  + "</div>"
  end;
