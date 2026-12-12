# The section "call graph" of the page (included by index.jq): the call graph of rivus against the calls of the ground truth of rivus-bench (scripts/bench/calls.sh, `make bench-calls`).
# $cov.calls is {rivus, rivus_bench, languages, total, langs: {<lang>: {lines, edge, uncertain, silent_miss, extra, extra_unprobed, implicit_edge, implicit_uncertain, implicit_no_edge}}} (see pages-build.sh);
# the field "calls" of a line of history.jsonl is {rivus, rivus_bench, langs}, and a line without it was measured before the calls: it is left out of the trend (unknown, not 0).
def ca_esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
def ca_sha: sub(" .*$"; "");
def ca_n($c; $k): $c[$k] // 0;
def calls_section($cov; $h):
  $cov.calls as $c
  | [$h[] | select(.calls != null)] as $hc
  # One entry per (commit, language); the ones whose numbers are the same as the entry of the same language before are left out of the table (the first and the latest of a language stay).
  | ([$hc | to_entries[] | . as $x | .value.calls.langs | to_entries[] | {i: $x.key, e: $x.value, l: .key, v: .value}]) as $all
  | ([$all | group_by(.l)[] | . as $g | range(0; length) | select(. == 0 or . == ($g | length) - 1 or $g[.].v != $g[. - 1].v) | $g[.]] | sort_by(.i)) as $kept
  | "<h2 id=\"calls\">call graph</h2><p class=\"lead\">rivus が出す call graph の edge(<code>rivus graph calls</code>)を、rivus-bench の call の正解の行と、行ごとに突き合わせた結果です。数字は rivus-bench の fixture の中の call だけを数えます。値の流れの計測(上)とは別の測定で、分類も別です。</p>"
  + "<div class=\"trend\"><p class=\"sub\">測った rivus <code>" + ($c.rivus | ca_sha | .[0:12] | ca_esc) + "</code> · rivus-bench <code>" + ($c.rivus_bench | ca_sha | .[0:12] | ca_esc) + "</code> · 行ごとの表: <a href=\"latest/calls.tsv\">latest/calls.tsv</a> · 数: <a href=\"latest/calls.json\">latest/calls.json</a> · <a href=\"latest/calls-summary.md\">latest/calls-summary.md</a></p>"
  + "<table id=\"calls-table\"><thead><tr><th>言語</th><th class=\"r\">正解の行</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">extra</th><th class=\"r\">extra_unprobed</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: edge なし</th></tr></thead><tbody>"
  + ([$c.langs | to_entries[] | . as $l | "<tr id=\"calls-" + (.key | ca_esc) + "\"><td>" + (.key | ca_esc) + "</td>"
      + ([("lines", "edge", "uncertain", "silent_miss", "extra", "extra_unprobed", "implicit_edge", "implicit_uncertain", "implicit_no_edge") as $k | "<td class=\"r" + (if ca_n($l.value; $k) == 0 then " z" else "" end) + "\" data-k=\"" + $k + "\">" + (ca_n($l.value; $k) | tostring) + "</td>"] | join("")) + "</tr>"] | join(""))
  + "</tbody></table>"
  + "<p class=\"sub\">正解の行 = edge + uncertain + silent_miss + implicit の 3 列。implicit な call(implicit: true)は別の列に数え、silent_miss には混ぜません。edge: call の位置から callee への edge がある。uncertain: edge は無いが、その位置に uncertainty がある。silent_miss: edge も uncertainty も無い(いちばん減らしたい数字)。extra: 正解に無い edge(正解の行の数には入れません)。extra_unprobed: 正解に無い edge のうち、正解が持てないもの(callee が probe の無い constructor。rivus-bench は本体のある関数にだけ probe を入れます)。extra には数えません。この測定には、まだ baseline(ratchet)がありません。</p>"
  + "<details><summary>コミットごとの推移(\($kept | length) / \($all | length))</summary>"
  + (if ($all | length) == 0 then "<p class=\"sub\">まだ記録がありません。</p>" else "<p class=\"sub\">数が同じ行が続く所は省いています(言語ごとに、前の行と数が同じ行。最初と最新は残します)。全部は <a href=\"history.jsonl\">history.jsonl</a> にあります。</p>"
      + "<table><thead><tr><th>rivus</th><th>rivus-bench</th><th>言語</th><th class=\"r\">正解の行</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">extra</th><th class=\"r\">extra_unprobed</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: edge なし</th></tr></thead><tbody>"
      + ([$kept[] | . as $x | $x.e as $e | {key: $x.l, value: $x.v} as $l
          | "<tr><td><code>" + ($e.calls.rivus | ca_sha | .[0:12] | ca_esc) + "</code></td><td><code>" + ($e.calls.rivus_bench | ca_sha | .[0:12] | ca_esc) + "</code></td><td>" + (.key | ca_esc) + "</td>"
            + ([("lines", "edge", "uncertain", "silent_miss", "extra", "extra_unprobed", "implicit_edge", "implicit_uncertain", "implicit_no_edge") as $k | "<td class=\"r\">" + (ca_n($l.value; $k) | tostring) + "</td>"] | join("")) + "</tr>"] | reverse | join(""))
      + "</tbody></table>"
    end)
  + "</details></div>";
