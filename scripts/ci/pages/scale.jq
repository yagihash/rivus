# The section "規模の見張り" of the page (included by index.jq): the watch on the scale of the analysis (scripts/ci/scale-watch.sh). The data is the field "scale" of the
# lines of history.jsonl (see pages-build.sh); a line without it was not measured and is left out of the trend.
def sc_esc: tostring | gsub("&"; "&amp;") | gsub("<"; "&lt;") | gsub(">"; "&gt;") | gsub("\""; "&quot;");
def sc_f($d): . * $d | round / $d;
# A small line chart (the svg stretches to the width of the column; the dot is a line of no length with a round cap, so that it does not become an ellipse) of the values (null left out), from 0 to the largest; the last point is the latest.
def sc_spark($vs; $label):
  ($vs | map(select(. != null))) as $v
  | if ($v | length) == 0 then "-" else
    ($v | max) as $mx | (if $mx < 1 then 1 else $mx end) as $top | ($v | length) as $n
    | "<div class=\"spw\"><svg class=\"sp\" viewBox=\"0 0 120 30\" preserveAspectRatio=\"none\" role=\"img\" aria-label=\"" + ($label | sc_esc) + ": " + ($v | map(tostring) | join(", ")) + "\"><line class=\"ax\" x1=\"4\" y1=\"26\" x2=\"116\" y2=\"26\"/>"
      + (if $n > 1 then "<polyline class=\"ln\" points=\"" + ([range(0; $n) as $i | "\(4 + $i * 112 / ($n - 1)),\(26 - $v[$i] * 22 / $top)"] | join(" ")) + "\"/>" else "" end)
      + "<line class=\"dot\" x1=\"\(if $n > 1 then 116 else 60 end)\" y1=\"\(26 - $v[-1] * 22 / $top)\" x2=\"\(if $n > 1 then 116 else 60 end)\" y2=\"\(26 - $v[-1] * 22 / $top)\"/></svg><span class=\"spv\">" + ($v[-1] | tostring) + "</span></div>"
  end;
def sc_ratio: if .infinite then "∞" elif .ratio == null then "-" else (.ratio | sc_f(100) | tostring) end;
def scale_section($h):
  [$h[] | select(.scale != null)] as $s
  | if ($s | length) == 0 then
      "<h2 id=\"scale\">規模の見張り</h2><div class=\"trend\"><p class=\"sub\">まだ記録がありません(main への push の測定で、記録が始まります)。</p></div>"
    else
      $s[-1] as $e | $e.scale as $l
      | "<h2 id=\"scale\">規模の見張り</h2><p class=\"lead\">形ごとに、入力の大きさを N、2N、4N にして rivus を走らせ、仕事の量(<code>stats</code> の数。ゲートは reanalyses、adds_total、summary_elems、summary_steps)と、時間と、ピークのメモリを集めた結果です。大きさを倍にしたときの仕事の量の比が形ごとの上限(今の比に 0.3 を足したもの。README の表)を超えると、測定が失敗します。Dart の形(rivus-bench の gen-scale)では、<code>rivus index</code> の時間(index)と、<code>rivus graph callers</code>・<code>rivus graph path</code> の時間も測ります(下の全部の表)。時間とメモリは記録だけで、失敗の条件には入れていません。</p>"
      + "<div class=\"trend\"><p class=\"sub\">最新の測定: rivus <code>" + ($e.rivus | sub(" .*$"; "") | .[0:12] | sc_esc) + "</code> · 全部で \($l.elapsed_seconds // "?") 秒 · \($s | length) 回の記録 · ゲート: " + (if $l.ok then "通過" else "失敗" end) + "。推移の線は、形ごとの最大の N の値です(右が新しい。0 から最大まで)。測る大きさを変えた回をまたぐと、線は途切れずにつながるので、変えた回の前後は比べないでください。</p>"
      + "<table class=\"scale\"><thead><tr><th>形</th><th>最大の N</th><th>倍にしたときの比(上限)</th><th>仕事の量(adds_total)</th><th>時間(ms)</th><th>index(ms)</th><th>メモリ(MiB)</th></tr></thead><tbody>"
      + ([$l.shapes[] | . as $sh
          | [$s[] | .scale.shapes[] | select(.name == $sh.name)] as $hs
          | "<tr><td>" + (.name | sc_esc) + "</td><td class=\"r\">\(.runs[-1].n)</td><td>"
            + ([.ratios[] | "<span class=\"" + (if .ok then "okr" else "ngr" end) + "\">" + (.metric | sc_esc) + " " + (.from_n | tostring) + "→" + (.to_n | tostring) + " " + sc_ratio + (if .limit != null then " (≤ \(.limit))" else "" end) + (if .ok then "" else " ✗" end) + "</span>"] | join("<br>"))
            + (if ($sh.ratios[0].limit // null) == null then "<br><span class=\"sub\">≤ \($sh.limit)</span>" else "" end) + "</td>"
            + "<td>" + sc_spark([$hs[] | .runs[-1].work.adds_total]; (.name + " adds_total")) + "</td>"
            + "<td>" + sc_spark([$hs[] | .runs[-1].duration_ms]; (.name + " 時間 ms")) + "</td>"
            + "<td>" + (if .runs[-1].index_ms == null then "-" else sc_spark([$hs[] | .runs[-1].index_ms]; (.name + " index ms")) end) + "</td>"
            + "<td>" + sc_spark([$hs[] | .runs[-1].peak_memory_bytes | if . == null then null else . / 1048576 | sc_f(10) end]; (.name + " メモリ MiB")) + "</td></tr>"] | join(""))
      + "</tbody></table>"
      + "<details><summary>最新の測定の全部(形 × 大きさ)</summary><table class=\"scale\"><thead><tr><th>形</th><th class=\"r\">N</th><th class=\"r\">時間 ms</th><th class=\"r\">壁の時間 ms</th><th class=\"r\">メモリ MiB</th><th class=\"r\">index ms</th><th class=\"r\">callers ms</th><th class=\"r\">path ms</th><th class=\"r\">抽出器 ms</th><th class=\"r\">rivus の読み ms</th><th>仕事の量</th></tr></thead><tbody>"
      + ([$l.shapes[] | . as $sh | .runs[] | "<tr><td>" + ($sh.name | sc_esc) + "</td><td class=\"r\">\(.n)</td><td class=\"r\">\(.duration_ms)</td><td class=\"r\">\(.wall_ms)</td><td class=\"r\">" + (.peak_memory_bytes / 1048576 | sc_f(10) | tostring) + "</td>" + ([.index_ms, .graph_callers_ms, .graph_path_ms, .extractor_ms, .read_ms | "<td class=\"r\">" + (if . == null then "-" else tostring end) + "</td>"] | join("")) + "<td><code>" + (.work | to_entries | map("\(.key)=\(.value)") | join(" ") | sc_esc) + "</code></td></tr>"] | join(""))
      + "</tbody></table></details></div>"
    end;
