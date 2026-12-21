# The section "scale check" of the page (included by index.jq): the watch on the scale of the analysis (scripts/ci/scale-watch.sh). The data is the field "scale" of the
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
# One ratio as "metric from→to ratio (≤ limit)" (the mark of a failure is added by the caller).
def sc_ratio_txt: (.from_n | tostring) + "→" + (.to_n | tostring) + " " + sc_ratio;
# How close a ratio is to its limit (ratio / limit); an infinite ratio is past any limit, one with no ratio or no limit is not rated.
def sc_close: if .infinite then 1e9 elif .ratio == null or .limit == null or .limit == 0 then -1 else .ratio / .limit end;
# The cell of the ratios of a shape: the one closest to its limit (a failed one first), marked "✗" when failed and "▲" when over 90% of the limit (the colour is not alone), and
# all of them in a <details> (opened with CSS only), a line per metric. The closed cell is one line, as high as a sparkline.
def sc_ratios($sh):
  .ratios as $rs
  | if ($rs | length) == 0 then (if ($sh.limit // null) != null then "<span class=\"sub\">≤ \($sh.limit)</span>" else "-" end) else
    ($rs | max_by([(if .ok then 0 else 1 end), sc_close])) as $w
    | ($w | sc_close) as $c
    | (if ($w.ok | not) then "ngr" elif $c > 0.9 then "nearr" else "okr" end) as $cls
    | "<span class=\"rt " + $cls + "\">" + ($w.metric | sc_esc) + " " + ($w | sc_ratio_txt) + (if $w.limit != null then " / \($w.limit)" else "" end) + (if ($w.ok | not) then " ✗" elif $c > 0.9 then " ▲" else "" end) + "</span>"
      + (if ($rs | length) > 1 then
          "<details class=\"rd\"><summary>All</summary><div>"
          + ([$rs[] | .metric] | reduce .[] as $m ([]; if index([$m]) != null then . else . + [$m] end) | map(. as $m
              | [$rs[] | select(.metric == $m)] as $g
              | "<div class=\"rl\">" + ($m | sc_esc) + " " + ([$g[] | (sc_close > 0.9) as $near | "<span class=\"" + (if (.ok | not) then "ngr" elif $near then "nearr" else "okr" end) + "\">" + sc_ratio_txt + (if (.ok | not) then " ✗" elif $near then " ▲" else "" end) + "</span>"] | join(" · ")) + (if $g[0].limit != null then " (≤ \($g[0].limit))" else "" end) + "</div>") | join(""))
          + "</div></details>"
        else "" end)
  end;
def scale_section($h):
  [$h[] | select(.scale != null)] as $s
  | if ($s | length) == 0 then
      "<h2 id=\"scale\">scale check</h2><div class=\"trend\"><p class=\"sub\">Nothing is recorded yet (recording starts with the measurement of a push to main).</p></div>"
    else
      $s[-1] as $e | $e.scale as $l
      | "<h2 id=\"scale\">scale check</h2><p class=\"lead\">For each shape, rivus runs with the size of the input (N) set to N, 2N and 4N, and the page records the work (the numbers of <code>stats</code>; the gate covers reanalyses, adds_total, summary_elems and summary_steps), the time and the peak memory. When the growth of the work as N doubles goes over the limit of its shape (the current value plus 0.3; the table in the README), the measurement fails. For the Dart shapes (gen-scale of rivus-bench) the page also measures the time of <code>rivus index</code> (index) and of <code>rivus graph callers</code> and <code>rivus graph path</code> (the full table below). Time and memory are only recorded, and are not a condition of failure.</p>"
      + "<div class=\"trend\"><p class=\"sub\">Latest measurement: rivus <code>" + ($e.rivus | sub(" .*$"; "") | .[0:12] | sc_esc) + "</code> · \($l.elapsed_seconds // "?") seconds in all · \($s | length) records · gate: " + (if $l.ok then "passed" else "failed" end) + ". The trend lines are the values at the largest N of each shape (the newest is on the right; from 0 to the largest). A line stays connected across a run where N was changed; do not compare the runs before and after such a change.</p>"
      + "<table class=\"scale\"><thead><tr><th>shape</th><th>Largest N</th><th>Growth when N doubles (limit)</th><th>Work (adds_total)</th><th>Time (ms)</th><th>index (ms)</th><th>Memory (MiB)</th></tr></thead><tbody>"
      + ([$l.shapes[] | . as $sh
          | [$s[] | .scale.shapes[] | select(.name == $sh.name)] as $hs
          | "<tr><td>" + (.name | sc_esc) + "</td><td class=\"r\">\(.runs[-1].n)</td><td>"
            + sc_ratios($sh) + "</td>"
            + "<td>" + sc_spark([$hs[] | .runs[-1].work.adds_total]; (.name + " adds_total")) + "</td>"
            + "<td>" + sc_spark([$hs[] | .runs[-1].duration_ms]; (.name + " time ms")) + "</td>"
            + "<td>" + (if .runs[-1].index_ms == null then "-" else sc_spark([$hs[] | .runs[-1].index_ms]; (.name + " index ms")) end) + "</td>"
            + "<td>" + sc_spark([$hs[] | .runs[-1].peak_memory_bytes | if . == null then null else . / 1048576 | sc_f(10) end]; (.name + " memory MiB")) + "</td></tr>"] | join(""))
      + "</tbody></table>"
      + "<details><summary>All of the latest measurement (shape × N)</summary><table class=\"scale\"><thead><tr><th>shape</th><th class=\"r\">N</th><th class=\"r\">time ms</th><th class=\"r\">wall ms</th><th class=\"r\">memory MiB</th><th class=\"r\">index ms</th><th class=\"r\">callers ms</th><th class=\"r\">path ms</th><th class=\"r\">extractor ms</th><th class=\"r\">read ms</th><th>Work (stats)</th></tr></thead><tbody>"
      + ([$l.shapes[] | . as $sh | .runs[] | "<tr><td>" + ($sh.name | sc_esc) + "</td><td class=\"r\">\(.n)</td><td class=\"r\">\(.duration_ms)</td><td class=\"r\">\(.wall_ms)</td><td class=\"r\">" + (.peak_memory_bytes / 1048576 | sc_f(10) | tostring) + "</td>" + ([.index_ms, .graph_callers_ms, .graph_path_ms, .extractor_ms, .read_ms | "<td class=\"r\">" + (if . == null then "-" else tostring end) + "</td>"] | join("")) + "<td><code>" + (.work | to_entries | map("\(.key)=\(.value)") | join(" ") | sc_esc) + "</code></td></tr>"] | join(""))
      + "</tbody></table></details></div>"
    end;
