# The section "programs" of the page (included by index.jq): the programs of rivus-bench (programs/<lang>/<name>: layers stacked, several sources and sinks in one program),
# counted per language and program by benchcmp programs. $cov.programs is {rivus_flags, languages, no_truth, flow: {<lang>: {programs: {<name>: {rows, classes, reasons, mixed_at}}, total: {rows, classes, reasons, mixed_at}}},
# calls: {<lang>: {programs: {<name>: {<count>:n}}, total: {<count>:n}}}, out_of_scope} (see pages-build.sh; classes has control_shared, a control that shares its places with a row that flows,
# and reasons is {<reason>: {<class>: n}}, mixed_at is {<kind>: rows} for the controls that were reported), or null for an artifact without it (then there is no section). $cov.programs_default is the same measured with the default flags
# (the rows of type string, no calls), or null. The programs are not in history.jsonl: the page shows the latest commit only.
# $sev, $names and $shapes come from index.jq (the order of the classes, their names, and their marks: "part", "ring" or "").
def pg_esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
def pg_n($t; $k): $t[$k] // 0;
def pg_cell($t; $k): "<td class=\"r" + (if pg_n($t; $k) == 0 then " z" elif $k == "silent_miss" or $k == "false_positive" then " ngr" else "" end) + "\">" + (pg_n($t; $k) | tostring) + "</td>";
# The classes of a row that flows, and of a control, from the heaviest failure to the lightest.
def pg_reached: ["silent_miss", "uncertain_miss", "match_caveat", "match", "implicit_reported", "implicit_not_reported"];
def pg_control: ["false_positive", "uncertain_false_positive", "control_ok", "control_shared", "control_data_dependent"];
def pg_reached_rows($t): [pg_reached[] as $k | pg_n($t; $k)] | add;
def pg_reasons: ["sanitised", "overwritten", "other-field", "wrong-instance", "before-write", "dead-branch", "other-request"] as $o | keys_unsorted as $k | ([$o[] | select(. as $r | $k | index($r))] + ([$k[] | select(. as $r | $o | index($r) | not)] | sort));
def programs_section($cov; $sev; $names; $shapes):
  def sw($c): "<span class=\"sw " + $shapes[$c] + "\" aria-hidden=\"true\"></span>";
  def head($c): "<th class=\"r k k-" + $c + "\" title=\"" + ($names[$c] | pg_esc) + "\">" + sw($c) + "</th>";
  def mini($t): "<div class=\"mini\" role=\"img\" aria-label=\"" + ([$sev[] | select(pg_n($t; .) > 0) | $names[.] + " " + (pg_n($t; .) | tostring)] | join(", ") | pg_esc) + "\">"
    + ([$sev[] | select(pg_n($t; .) > 0) | "<i class=\"k k-" + . + " " + $shapes[.] + "\" style=\"flex:" + (pg_n($t; .) | tostring) + " 1 0\"></i>"] | join("")) + "</div>";
  def reachedrow($lang; $name; $t; $cls): "<tr class=\"" + $cls + "\"><td>" + $lang + "</td><td>" + $name + "</td><td class=\"r\">" + (pg_reached_rows($t.classes // {}) | tostring) + "</td><td class=\"bar\">" + mini(($t.classes // {}) | with_entries(select(.key | IN(pg_reached[])))) + "</td>"
    + ([pg_reached[] as $k | pg_cell($t.classes // {}; $k)] | join("")) + "</tr>";
  def reachedtable($id; $flow; $langs):
    "<table id=\"" + $id + "\"><thead><tr><th>Language</th><th>program</th><th class=\"r\">Flowing pairs</th><th>Share</th>" + ([pg_reached[] | head(.)] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | $flow[$l] as $f | ($l | pg_esc) as $le
        | ([($f.programs // {}) as $fp | $fp | keys[] as $n | reachedrow($le; $n | pg_esc; $fp[$n]; (if $n == ($fp | keys | first) then "first" else "" end))] | join(""))
          + reachedrow($le; "<b>Total</b>"; $f.total; "sum")] | join(""))
    + "</tbody></table>";
  def controlrow($lang; $name; $reason; $t; $cls): "<tr class=\"" + $cls + "\"><td>" + $lang + "</td><td>" + $name + "</td><td>" + ($reason | pg_esc) + "</td>" + ([pg_control[] as $k | pg_cell($t; $k)] | join("")) + "</tr>";
  def controltable($id; $flow; $langs):
    "<table id=\"" + $id + "\"><thead><tr><th>Language</th><th>program</th><th>reason</th>" + ([pg_control[] | if . == "control_shared" then "<th class=\"r\" title=\"A control whose source and sink are at the same positions as a flowing pair (it flows in another scenario). Positions cannot tell them apart, so it is counted neither as a false positive nor as control OK\">control_shared</th>" elif . == "control_data_dependent" then "<th class=\"r\" title=\"A control that the truth marks as data_dependent (whether it flows is decided by data or state at run time, and cannot be decided statically). It is counted neither as a false positive nor as control OK\">control_data_dependent</th>" else head(.) end] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | $flow[$l] as $f | ($l | pg_esc) as $le
        | ([($f.programs // {}) as $fp | $fp | keys[] as $n | ($fp[$n].reasons // {}) as $r | $r | pg_reasons[] as $x | controlrow($le; $n | pg_esc; $x; $r[$x]; "")] | join(""))
          + ([($f.total.reasons // {}) as $r | $r | pg_reasons[] as $x | controlrow($le; "<b>Total</b>"; $x; $r[$x]; "sum")] | join(""))] | join(""))
    + "</tbody></table>";
  if $cov.programs == null then "" else
  $cov.programs as $p
  | (($p.flow // {}) | keys) as $fl
  | "<h2 id=\"programs\">programs (programs with layers)</h2><p class=\"lead\">A program of rivus-bench (<code>programs/&lt;language&gt;/&lt;name&gt;/</code>) stacks layers (decode, validation, a service behind an interface, a repository, a closure, generics, a fake in place of I/O) as a request handler, a configuration loader, an event loop or a pipeline does, with several sources and sinks in one program. The truth is which source flows to which sink and which does not, and a pair that does not flow (a control) has a reason (<code>reason</code>). They are counted per language × program, by the classes of the flow and by the classes of the call. They are not mixed with the tables above (the rows of <code>truth/</code>) or combos.</p>"
  + "<div class=\"trend\"><h3>Flow of values: pairs that flow</h3><p class=\"sub\">Measured with <code>rivus analyze " + (($p.rivus_flags // []) | join(" ") | pg_esc) + "</code>. The class of each row: <a href=\"latest/programs/rows.tsv\">latest/programs/rows.tsv</a> (for a pair of silent miss, the <code>cut</code> column shows the first layer where the edges of the call graph break) · counts: <a href=\"latest/programs/programs.json\">latest/programs/programs.json</a></p>"
  + reachedtable("programs-flow"; $p.flow; $fl)
  + "<p class=\"sub\">The marks of the columns are the classes of \"Totals by language\" above, from the heaviest failure to the lightest (the heaviest on the left). The red numbers are silent miss.</p>"
  + "<h3>Flow of values: pairs that do not flow (controls), by reason</h3>"
  + controltable("programs-control"; $p.flow; $fl)
  + "<p class=\"sub\">A control is a pair built so that nothing flows (<code>sanitised</code>: a value that went through a sanitiser reaches the sink, <code>overwritten</code>: overwritten, <code>other-field</code>: another field, <code>wrong-instance</code>: another instance, <code>before-write</code>: read before it is written, <code>dead-branch</code>: a branch that is not taken, <code>other-request</code>: the value of another request). rivus reads the whole program and names a finding by the positions of its source and sink, so a control at the same positions as a pair that flows in another scenario (mostly <code>other-request</code>) cannot be told apart by position. It is counted apart as <code>control_shared</code> (a control whose pair at the same positions flows in another scenario), and is put in neither false positive nor control OK. In the same way, a control that the truth marks as <code>data_dependent</code> (whether it flows is decided by data or state at run time, and cannot be decided statically) is counted apart as <code>control_data_dependent</code> (a row that is both goes here).</p>"
  + ($p.out_of_scope // {} | [to_entries[] | select(.value > 0) | .key + " " + (.value | tostring) + " rows"] | if length > 0 then "<p class=\"sub\">Rows out of scope and not counted: " + (join(", ") | pg_esc) + ".</p>" else "" end)
  + ($cov.programs_default as $d
    | (if $d == null then [] else [($d.flow // {}) | to_entries[] | select((.value.total.rows // 0) > 0) | .key] end) as $dl
    | if ($dl | length) == 0 then "" else
      "<h3>Flow of values (default flags, string rows)</h3><p class=\"sub\">Measured with <code>rivus analyze " + (($d.rivus_flags // []) | join(" ") | pg_esc) + "</code> (without <code>-numeric-taint</code>), only the rows whose type is string. Counts: <a href=\"latest/programs/default/programs.json\">latest/programs/default/programs.json</a> · the class of each row: <a href=\"latest/programs/default/rows.tsv\">latest/programs/default/rows.tsv</a></p>"
      + reachedtable("programs-flow-default"; $d.flow; $dl)
      + controltable("programs-control-default"; $d.flow; $dl)
    end)
  + (if (($p.calls // {}) | length) == 0 then "" else
      "<h3>call graph</h3><p class=\"sub\">The classes are the same as in \"call graph\" above. The same call is counted as one row even when it is on the path of different scenarios. The class of each row: <a href=\"latest/programs/calls.tsv\">latest/programs/calls.tsv</a></p>"
      + "<table id=\"programs-calls\"><thead><tr><th>Language</th><th>program</th><th class=\"r\">Truth rows</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: no edge</th><th class=\"r\">extra</th></tr></thead><tbody>"
      + ([$p.calls | keys[] as $l | $p.calls[$l] as $k | ($k.programs // {}) as $kp | ($l | pg_esc) as $le
          | ([$kp | keys[] as $n | "<tr class=\"" + (if $n == ($kp | keys | first) then "first" else "" end) + "\"><td>" + $le + "</td><td>" + ($n | pg_esc) + "</td>" + ([["lines", "edge", "uncertain", "silent_miss", "implicit_edge", "implicit_uncertain", "implicit_no_edge", "extra"][] as $c | pg_cell($kp[$n]; $c)] | join("")) + "</tr>"] | join(""))
            + "<tr class=\"sum\"><td>" + $le + "</td><td><b>Total</b></td>" + ([["lines", "edge", "uncertain", "silent_miss", "implicit_edge", "implicit_uncertain", "implicit_no_edge", "extra"][] as $c | pg_cell($k.total; $c)] | join("")) + "</tr>"] | join(""))
      + "</tbody></table>"
    end)
  + "</div>"
  end;
