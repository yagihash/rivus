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
    "<table id=\"" + $id + "\"><thead><tr><th>言語</th><th>program</th><th class=\"r\">流れる組</th><th>割合</th>" + ([pg_reached[] | head(.)] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | $flow[$l] as $f | ($l | pg_esc) as $le
        | ([($f.programs // {}) as $fp | $fp | keys[] as $n | reachedrow($le; $n | pg_esc; $fp[$n]; (if $n == ($fp | keys | first) then "first" else "" end))] | join(""))
          + reachedrow($le; "<b>合計</b>"; $f.total; "sum")] | join(""))
    + "</tbody></table>";
  def controlrow($lang; $name; $reason; $t; $cls): "<tr class=\"" + $cls + "\"><td>" + $lang + "</td><td>" + $name + "</td><td>" + ($reason | pg_esc) + "</td>" + ([pg_control[] as $k | pg_cell($t; $k)] | join("")) + "</tr>";
  def controltable($id; $flow; $langs):
    "<table id=\"" + $id + "\"><thead><tr><th>言語</th><th>program</th><th>reason</th>" + ([pg_control[] | if . == "control_shared" then "<th class=\"r\" title=\"流れる組と source・sink の位置が同じ control(別のシナリオでは流れる)。位置では見分けられないので、false positive にも control OK にも数えない\">control_shared</th>" elif . == "control_data_dependent" then "<th class=\"r\" title=\"正解に data_dependent の印が付いた control(通るかは実行時のデータや状態で決まり、静的には決められない)。false positive にも control OK にも数えない\">control_data_dependent</th>" else head(.) end] | join("")) + "</tr></thead><tbody>"
    + ([$langs[] as $l | $flow[$l] as $f | ($l | pg_esc) as $le
        | ([($f.programs // {}) as $fp | $fp | keys[] as $n | ($fp[$n].reasons // {}) as $r | $r | pg_reasons[] as $x | controlrow($le; $n | pg_esc; $x; $r[$x]; "")] | join(""))
          + ([($f.total.reasons // {}) as $r | $r | pg_reasons[] as $x | controlrow($le; "<b>合計</b>"; $x; $r[$x]; "sum")] | join(""))] | join(""))
    + "</tbody></table>";
  if $cov.programs == null then "" else
  $cov.programs as $p
  | (($p.flow // {}) | keys) as $fl
  | "<h2 id=\"programs\">programs(layer を重ねた program)</h2><p class=\"lead\">rivus-bench の program(<code>programs/&lt;言語&gt;/&lt;名前&gt;/</code>)は、request handler、設定の読み込み、event loop、pipeline のように、layer(decode、validation、interface の先の service、repository、closure、generics、I/O の代わりの fake)を重ね、1 つの program に複数の source と sink を置いたものです。正解は「どの source がどの sink に流れるか、流れないか」で、流れない組(control)には理由(<code>reason</code>)が付いています。flow の分類と call の分類で、言語 × program ごとに数えています。上の表(<code>truth/</code> の行)や combos とは混ぜていません。</p>"
  + "<div class=\"trend\"><h3>値の流れ: 流れる組</h3><p class=\"sub\"><code>rivus analyze " + (($p.rivus_flags // []) | join(" ") | pg_esc) + "</code> で測っています。行ごとの分類: <a href=\"latest/programs/rows.tsv\">latest/programs/rows.tsv</a>(silent miss の組は、<code>cut</code> 列に、call graph の edge が途切れた最初の layer が出ます) · 数: <a href=\"latest/programs/programs.json\">latest/programs/programs.json</a></p>"
  + reachedtable("programs-flow"; $p.flow; $fl)
  + "<p class=\"sub\">列の印は上の「言語ごとの集計」と同じ分類で、失敗の重い順(左ほど重い)です。赤い数字は silent miss です。</p>"
  + "<h3>値の流れ: 流れない組(control)を reason ごとに</h3>"
  + controltable("programs-control"; $p.flow; $fl)
  + "<p class=\"sub\">control は、流れないように作った組です(<code>sanitised</code>: sanitiser を通した値が sink に届く、<code>overwritten</code>: 上書き、<code>other-field</code>: 別の field、<code>wrong-instance</code>: 別の instance、<code>before-write</code>: 書く前に読む、<code>dead-branch</code>: 通らない branch、<code>other-request</code>: 別の request の値)。rivus は program 全体を読み、finding は source と sink の位置で名指すので、別のシナリオで流れる組と位置が同じ control(多くは <code>other-request</code>)は、位置では見分けられません。それは <code>control_shared</code>(同じ位置の組が別のシナリオでは流れる control)に分けて数え、false positive にも control OK にも入れません。同じく、正解に <code>data_dependent</code> の印が付いた control(通るかが実行時のデータや状態で決まり、静的には決められない)は <code>control_data_dependent</code> に分けて数えます(両方に当たる行はこちら)。</p>"
  + ($p.out_of_scope // {} | [to_entries[] | select(.value > 0) | .key + " " + (.value | tostring) + " 行"] | if length > 0 then "<p class=\"sub\">対象外で数えていない行: " + (join(", ") | pg_esc) + "。</p>" else "" end)
  + ($cov.programs_default as $d
    | (if $d == null then [] else [($d.flow // {}) | to_entries[] | select((.value.total.rows // 0) > 0) | .key] end) as $dl
    | if ($dl | length) == 0 then "" else
      "<h3>値の流れ(既定の flag、文字列の行)</h3><p class=\"sub\"><code>rivus analyze " + (($d.rivus_flags // []) | join(" ") | pg_esc) + "</code>(<code>-numeric-taint</code> なし)で、型が文字列の行だけを測っています。数: <a href=\"latest/programs/default/programs.json\">latest/programs/default/programs.json</a> · 行ごとの分類: <a href=\"latest/programs/default/rows.tsv\">latest/programs/default/rows.tsv</a></p>"
      + reachedtable("programs-flow-default"; $d.flow; $dl)
      + controltable("programs-control-default"; $d.flow; $dl)
    end)
  + (if (($p.calls // {}) | length) == 0 then "" else
      "<h3>call graph</h3><p class=\"sub\">分類は上の「call graph」と同じです。同じ call は、通るシナリオが違っても 1 行に数えます。行ごとの分類: <a href=\"latest/programs/calls.tsv\">latest/programs/calls.tsv</a></p>"
      + "<table id=\"programs-calls\"><thead><tr><th>言語</th><th>program</th><th class=\"r\">正解の行</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: edge なし</th><th class=\"r\">extra</th></tr></thead><tbody>"
      + ([$p.calls | keys[] as $l | $p.calls[$l] as $k | ($k.programs // {}) as $kp | ($l | pg_esc) as $le
          | ([$kp | keys[] as $n | "<tr class=\"" + (if $n == ($kp | keys | first) then "first" else "" end) + "\"><td>" + $le + "</td><td>" + ($n | pg_esc) + "</td>" + ([["lines", "edge", "uncertain", "silent_miss", "implicit_edge", "implicit_uncertain", "implicit_no_edge", "extra"][] as $c | pg_cell($kp[$n]; $c)] | join("")) + "</tr>"] | join(""))
            + "<tr class=\"sum\"><td>" + $le + "</td><td><b>合計</b></td>" + ([["lines", "edge", "uncertain", "silent_miss", "implicit_edge", "implicit_uncertain", "implicit_no_edge", "extra"][] as $c | pg_cell($k.total; $c)] | join("")) + "</tr>"] | join(""))
      + "</tbody></table>"
    end)
  + "</div>"
  end;
