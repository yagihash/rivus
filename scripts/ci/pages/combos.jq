# The section "combos" of the page (included by index.jq): the combos of rivus-bench (combos/<lang>/: the syntax of a row inside a context), counted per language
# and context by benchcmp combos. $cov.combos is {rivus_flags, languages, no_truth, flow: {<lang>: {rows, total: {<class>:n}, contexts: {<ctx>: {rows, classes: {<class>:n}}}}},
# calls: {<lang>: {total: {<count>:n}, contexts: {<ctx>: {<count>:n}}}}, out_of_scope: {<lang>: n}} (see pages-build.sh), or null for an artifact without it (then there is no section).
# $cov.combos_default is the same counts measured with the default flags (benchcmp combos -default-flags -calls=false: the flow rows of type string, no calls),
# {rivus_flags, languages, flow, out_of_scope}, or null for an artifact without it; it has a flow table of its own (the languages with rows of type string only).
# The field "combos" of a line of history.jsonl is {flow: {<lang>: {rows, total}}, calls: {<lang>: <total>}}; a line without it was measured before the combos (left out of the history).
# The return direction of a language (rivus-bench v0.11.0, the callee runs the syntax and returns the result) is counted apart under the key "<lang>:ret" in every map
# (languages, no_truth, flow, calls, out_of_scope, and the history), and so is the one of a callee in another module (rivus-bench v0.18.0, contexts xmod and xwork): "<lang>:xmod", and the async contexts (rivus-bench v0.19.0; await, then, listen, awaitfor, and "<ctx>:ret" for their return direction): "<lang>:async"; the tables split the key into the columns 言語 and 向き ("arg" for the key of a language alone).
# $sev, $names and $shapes come from index.jq (the order of the classes, their names, and their marks: "part", "ring" or "").
def cb_esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
def cb_sha: sub(" .*$"; "");
# The contexts in the order of rivus-bench (README of combos), then any other one by name.
def cb_ctxs: ["call", "closure", "iface", "field", "elem", "file", "pkg", "generic", "ref", "mixin", "bound", "impl-arg", "impl-ret", "bound-dyn", "xmod", "xmod-deep", "xmod-method", "xwork", "await", "await:ret", "then", "then:ret", "listen", "listen:ret", "awaitfor", "awaitfor:ret", "listen-async", "listen-async:ret", "go", "go:ret", "chan", "chan:ret", "wg", "wg:ret", "thread", "thread:ret", "mpsc", "mpsc:ret", "scope", "scope:ret", "reflect-call", "reflect-call:ret", "reflect-method", "reflect-method:ret", "reflect-index", "reflect-index:ret", "dynamic-call", "dynamic-call:ret", "dynamic-fn", "dynamic-fn:ret", "fn-apply", "fn-apply:ret", "any-downcast", "any-downcast:ret", "any-method", "any-method:ret", "try-rethrow", "try-rethrow-q", "try-swallow", "try-return", "try-finally", "call+generic", "call+generic:ret", "call+iface", "call+iface:ret", "call+closure", "call+closure:ret", "generic+call", "generic+call:ret", "generic+iface", "generic+iface:ret", "generic+closure", "generic+closure:ret", "iface+call", "iface+call:ret", "iface+generic", "iface+generic:ret", "iface+closure", "iface+closure:ret", "closure+call", "closure+call:ret", "closure+generic", "closure+generic:ret", "closure+iface", "closure+iface:ret", "field+closure", "field+closure:ret", "closure+field", "closure+field:ret", "field+iface", "field+iface:ret", "iface+field", "iface+field:ret", "ref+closure", "ref+closure:ret", "closure+ref", "closure+ref:ret", "ref+iface", "ref+iface:ret", "iface+ref", "iface+ref:ret", "closure+closure", "closure+closure:ret", "iface+iface", "iface+iface:ret", "generic+generic", "generic+generic:ret"] as $o | keys_unsorted as $k | ([$o[] | select(. as $c | $k | index($c))] + ([$k[] | select(. as $c | $o | index($c) | not)] | sort));
def cb_lang: split(":")[0];
def cb_dir: (split(":")[1:] | first) // "arg";
def cb_n($t; $k): $t[$k] // 0;
def cb_cell($t; $k): "<td class=\"r" + (if cb_n($t; $k) == 0 then " z" elif $k == "silent_miss" then " ngr" else "" end) + "\">" + (cb_n($t; $k) | tostring) + "</td>";
def cb_calls_keys: ["lines", "edge", "uncertain", "silent_miss", "implicit_edge", "implicit_uncertain", "implicit_no_edge"];
def combos_section($cov; $h; $sev; $names; $shapes):
  def sw($c): "<span class=\"sw " + $shapes[$c] + "\" aria-hidden=\"true\"></span>";
  def mini($t): "<div class=\"mini\" role=\"img\" aria-label=\"" + ([$sev[] | select(cb_n($t; .) > 0) | $names[.] + " " + (cb_n($t; .) | tostring)] | join(", ") | cb_esc) + "\">"
    + ([$sev[] | select(cb_n($t; .) > 0) | "<i class=\"k k-" + . + " " + $shapes[.] + "\" style=\"flex:" + (cb_n($t; .) | tostring) + " 1 0\"></i>"] | join("")) + "</div>";
  def flowrow($lang; $ctx; $rows; $t; $cls): "<tr class=\"" + $cls + "\"><td>" + ($lang | cb_lang) + "</td><td>" + ($lang | cb_dir) + "</td><td>" + $ctx + "</td><td class=\"r\">" + ($rows | tostring) + "</td><td class=\"bar\">" + mini($t) + "</td>" + ([$sev[] as $c | cb_cell($t; $c)] | join("")) + "</tr>";
  def callrow($lang; $ctx; $t; $cls; $extra): "<tr class=\"" + $cls + "\"><td>" + ($lang | cb_lang) + "</td><td>" + ($lang | cb_dir) + "</td><td>" + $ctx + "</td>" + ([cb_calls_keys[] as $k | cb_cell($t; $k)] | join("")) + $extra + "</tr>";
  if $cov.combos == null then "" else
  $cov.combos as $c
  | [$h[] | select(.combos != null)] as $hc
  # One entry per (commit, language); the ones whose numbers are the same as the entry of the same language before are left out of the table (the first and the latest of a language stay).
  | ([$hc | to_entries[] | . as $x | (.value.combos.flow // {}) | keys[] as $l | {i: $x.key, e: $x.value, l: $l, f: $x.value.combos.flow[$l], k: [$x.value.combos.flow[$l], $x.value.combos.calls[$l]]}]) as $all
  | ([$all | group_by(.l)[] | . as $g | range(0; length) | select(. == 0 or . == ($g | length) - 1 or $g[.].k != $g[. - 1].k) | $g[.]] | sort_by(.i)) as $kept
  | (($c.flow // {}) | keys) as $fl
  | "<h2 id=\"combos\">combos(context ごと)</h2><p class=\"lead\">rivus-bench の combo の行(<code>combos/&lt;言語&gt;/</code>)は、上の行と同じ構文を、別の context(callee、closure、interface、field、別の file、別の package など)の中に置いたものです。言語 × context ごとに、flow の分類と call の分類で数えています。上の表(<code>truth/</code> の行)とは混ぜていません。同じ構文でも context によって結果が変わるなら、その context の扱いに穴があります。</p>"
  + "<div class=\"trend\"><h3>値の流れ</h3><p class=\"sub\"><code>rivus analyze " + (($c.rivus_flags // []) | join(" ") | cb_esc) + "</code> で測っています。行ごとの分類: <a href=\"latest/combo-rows.tsv\">latest/combo-rows.tsv</a> · 数: <a href=\"latest/combos.json\">latest/combos.json</a></p>"
  + "<table id=\"combos-flow\"><thead><tr><th>言語</th><th>向き</th><th>context</th><th class=\"r\">行</th><th>割合</th>" + ([$sev[] | "<th class=\"r k k-" + . + "\" title=\"" + ($names[.] | cb_esc) + "\">" + sw(.) + "</th>"] | join("")) + "</tr></thead><tbody>"
  + ([$fl[] as $l | $c.flow[$l] as $f | ($l | cb_esc) as $le
      | ([$f.contexts // {} | cb_ctxs[] as $x | flowrow($le; $x | cb_esc; $f.contexts[$x].rows // 0; $f.contexts[$x].classes // {}; (if $x == ($f.contexts | cb_ctxs | first) then "first" else "" end))] | join(""))
        + flowrow($le; "<b>合計</b>"; $f.rows // 0; $f.total // {}; "sum")] | join(""))
  + "</tbody></table>"
  + "<p class=\"sub\">列の印は上の「言語ごとの集計」と同じ分類で、失敗の重い順(左ほど重い)です。印にカーソルを置くと分類の名前が出ます。赤い数字は silent miss です。向きは <code>arg</code>(引数の向き: callee の引数から sink に渡す)と <code>ret</code>(戻り値の向き: callee が構文を走らせて結果を返し、caller が sink に渡す。行の id は <code>&lt;言語&gt;-&lt;fixture&gt;@&lt;context&gt;:ret</code>)と <code>xmod</code>(callee が、自分の manifest を持つ別のモジュールにある向き。context は <code>xmod</code> と、Go だけの <code>xwork</code>(<code>go.work</code> でつなぐ)。行の id は <code>&lt;言語&gt;-&lt;fixture&gt;@xmod</code> か <code>@xwork</code>)と <code>async</code>(callee が非同期の context の先にある向き。context は <code>await</code>(await される async 関数)、<code>then</code>(<code>Future.then</code> のコールバック)、<code>listen</code>(Stream の listener)、<code>listen-async</code>(既定の、sync でない <code>StreamController</code> の listener。site は <code>add</code> の call)、<code>await for</code> の <code>awaitfor</code>(以上 Dart)と、Go の <code>go</code>(<code>go f(src)</code>、結果は一度きりの chan で戻る)、<code>chan</code>(バッファの無い chan で送って受ける)、<code>wg</code>(goroutine が共有の変数に書き、caller が <code>sync.WaitGroup.Wait()</code> の後に読む)と、Rust の <code>thread</code>(<code>thread::spawn</code> のスレッドが結果を返す)、<code>mpsc</code>(<code>mpsc::channel</code> で送って受ける)、<code>scope</code>(<code>thread::scope</code> の中のスレッドが結果を返す)。戻り値の向きの行は context に <code>:ret</code> が付き、<code>await:ret</code> のように別の行になる)と <code>dyn</code>(callee を、関数の名前を書かずに呼ぶ向き。context は Go の <code>reflect-call</code>・<code>reflect-method</code>・<code>reflect-index</code>(<code>reflect.Value.Call</code>)、Dart の <code>dynamic-call</code>・<code>dynamic-fn</code>(<code>dynamic</code> の call)・<code>fn-apply</code>(<code>Function.apply</code>)、Rust の <code>any-downcast</code>・<code>any-method</code>(<code>Box&lt;dyn Any&gt;</code> を <code>downcast</code> で戻して呼ぶ)。戻り値の向きの行は <code>:ret</code> が付く)と <code>nest</code>(callee を、2 つの context の入れ子の先に置く向き。Go と Dart と Rust。context は <code>&lt;外&gt;+&lt;内&gt;</code>(例: <code>call+generic</code>、<code>iface+field</code>、<code>closure+closure</code>。同期の組は Go と Rust で 23 通り、Dart は <code>ref</code> の組が無いので 19 通り)で、<code>+</code> も context の名前の一部です。行の id は <code>&lt;言語&gt;-&lt;fixture&gt;@&lt;外&gt;+&lt;内&gt;</code>、戻り値の向きは <code>:ret</code> が付く)と <code>try</code>(callee を、try の中や try をまたぐ流れの先に置く向き。context は <code>try-rethrow</code>(例外を投げ直す)・<code>try-swallow</code>(例外を握りつぶす)・<code>try-return</code>(try の中で return する)・<code>try-finally</code>(finally を通る)。Go では defer と recover の中で走るクロージャで書く)で、数も ratchet も分けています。"
  + (if (($c.no_truth // []) | length) > 0 then " combos の正解が無い言語(" + ($c.no_truth | map(if cb_dir == "ret" then cb_lang + " の戻り値" elif cb_dir == "xmod" then cb_lang + " の別のモジュール" elif cb_dir == "async" then cb_lang + " の非同期" elif cb_dir == "dyn" then cb_lang + " の dynamic call" elif cb_dir == "nest" then cb_lang + " の入れ子の context" elif cb_dir == "try" then cb_lang + " の try" else cb_lang end) | join("、") | cb_esc) + ")は測っていません。" else "" end)
  + ([($c.out_of_scope // {}) | to_entries[] | select(.value > 0) | (.key | cb_lang) + "(" + (.key | cb_dir) + ") " + (.value | tostring) + " 行"] | if length > 0 then " 対象外で数えていない行: " + (join(", ") | cb_esc) + "。" else "" end)
  + "</p>"
  + ($cov.combos_default as $d
    | (if $d == null then [] else [($d.flow // {}) | to_entries[] | select((.value.rows // 0) > 0) | .key] end) as $dl
    | if ($dl | length) == 0 then "" else
      "<h3>値の流れ(既定の flag、文字列の行)</h3><p class=\"sub\"><code>rivus analyze " + (($d.rivus_flags // []) | join(" ") | cb_esc) + "</code>(<code>-numeric-taint</code> なし)で、型が文字列の行だけを測っています。数: <a href=\"latest/default/combos.json\">latest/default/combos.json</a> · 行ごとの分類: <a href=\"latest/default/combo-rows.tsv\">latest/default/combo-rows.tsv</a></p>"
      + "<table id=\"combos-flow-default\"><thead><tr><th>言語</th><th>向き</th><th>context</th><th class=\"r\">行</th><th>割合</th>" + ([$sev[] | "<th class=\"r k k-" + . + "\" title=\"" + ($names[.] | cb_esc) + "\">" + sw(.) + "</th>"] | join("")) + "</tr></thead><tbody>"
      + ([$dl[] as $l | $d.flow[$l] as $f | ($l | cb_esc) as $le
          | ([$f.contexts // {} | cb_ctxs[] as $x | flowrow($le; $x | cb_esc; $f.contexts[$x].rows // 0; $f.contexts[$x].classes // {}; (if $x == ($f.contexts | cb_ctxs | first) then "first" else "" end))] | join(""))
            + flowrow($le; "<b>合計</b>"; $f.rows // 0; $f.total // {}; "sum")] | join(""))
      + "</tbody></table><p class=\"sub\">型が文字列の行の無い言語は表にありません。整数の行は <code>-numeric-taint</code> なしでは追わないので数えていません。</p>"
    end)
  + (if (($c.calls // {}) | length) == 0 then "" else
      "<h3>call graph</h3><p class=\"sub\">分類は上の「call graph」と同じです。行ごとの分類: <a href=\"latest/combo-calls.tsv\">latest/combo-calls.tsv</a></p>"
      + "<table id=\"combos-calls\"><thead><tr><th>言語</th><th>向き</th><th>context</th><th class=\"r\">正解の行</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: edge なし</th><th class=\"r\">extra</th><th class=\"r\">extra_unprobed</th></tr></thead><tbody>"
      + ([$c.calls | keys[] as $l | $c.calls[$l] as $k | ($l | cb_esc) as $le
          | ([$k.contexts // {} | cb_ctxs[] as $x | callrow($le; $x | cb_esc; $k.contexts[$x]; (if $x == ($k.contexts | cb_ctxs | first) then "first" else "" end); "<td class=\"r z\">–</td><td class=\"r z\">–</td>")] | join(""))
            + callrow($le; "<b>合計</b>"; $k.total // {}; "sum"; cb_cell($k.total // {}; "extra") + cb_cell($k.total // {}; "extra_unprobed"))] | join(""))
      + "</tbody></table><p class=\"sub\">extra と extra_unprobed は正解の行ではないので context を持たず、言語の合計にだけ数えます。</p>"
    end)
  + "<details><summary>コミットごとの推移(\($kept | length) / \($all | length))</summary>"
  + (if ($all | length) == 0 then "<p class=\"sub\">まだ記録がありません。</p>" else "<p class=\"sub\">数が同じ行が続く所は省いています(言語ごとに、前の行と数が同じ行。最初と最新は残します)。全部は <a href=\"history.jsonl\">history.jsonl</a> にあります。</p>"
      + "<table><thead><tr><th>rivus</th><th>rivus-bench</th><th>言語</th><th>向き</th><th class=\"r\">行</th>" + ([$sev[] | "<th class=\"r k k-" + . + "\" title=\"" + ($names[.] | cb_esc) + "\">" + sw(.) + "</th>"] | join("")) + "<th class=\"r\">call graph: silent_miss</th></tr></thead><tbody>"
      + ([$kept[] | . as $x | $x.e as $e | $x.l as $l | $x.f as $f
          | "<tr><td><code>" + ($e.rivus | cb_sha | .[0:12] | cb_esc) + "</code></td><td><code>" + ($e.rivus_bench | cb_sha | .[0:12] | cb_esc) + "</code></td><td>" + ($l | cb_lang | cb_esc) + "</td><td>" + ($l | cb_dir | cb_esc) + "</td><td class=\"r\">" + ($f.rows // 0 | tostring) + "</td>"
            + ([$sev[] as $s | cb_cell($f.total // {}; $s)] | join(""))
            + (if $e.combos.calls[$l] == null then "<td class=\"r z\">–</td>" else cb_cell($e.combos.calls[$l]; "silent_miss") end) + "</tr>"] | reverse | join(""))
      + "</tbody></table>"
    end)
  + "</details></div>"
  end;
