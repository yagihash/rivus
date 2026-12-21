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
  | "<h2 id=\"calls\">call graph</h2><p class=\"lead\">The edges of the call graph that rivus gives (<code>rivus graph calls</code>), compared row by row with the rows of the truth of calls in rivus-bench. Only the calls inside the fixtures of rivus-bench are counted. This is a measurement apart from the one of the flow of values (above), with classes of its own.</p>"
  + "<div class=\"trend\"><p class=\"sub\">Measured rivus <code>" + ($c.rivus | ca_sha | .[0:12] | ca_esc) + "</code> · rivus-bench <code>" + ($c.rivus_bench | ca_sha | .[0:12] | ca_esc) + "</code> · rows: <a href=\"latest/calls.tsv\">latest/calls.tsv</a> · counts: <a href=\"latest/calls.json\">latest/calls.json</a> · <a href=\"latest/calls-summary.md\">latest/calls-summary.md</a></p>"
  + "<table id=\"calls-table\"><thead><tr><th>Language</th><th class=\"r\">Truth rows</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">extra</th><th class=\"r\">extra_unprobed</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: no edge</th></tr></thead><tbody>"
  + ([$c.langs | to_entries[] | . as $l | "<tr id=\"calls-" + (.key | ca_esc) + "\"><td>" + (.key | ca_esc) + "</td>"
      + ([("lines", "edge", "uncertain", "silent_miss", "extra", "extra_unprobed", "implicit_edge", "implicit_uncertain", "implicit_no_edge") as $k | "<td class=\"r" + (if ca_n($l.value; $k) == 0 then " z" else "" end) + "\" data-k=\"" + $k + "\">" + (ca_n($l.value; $k) | tostring) + "</td>"] | join("")) + "</tr>"] | join(""))
  + "</tbody></table>"
  + "<p class=\"sub\">Truth rows = edge + uncertain + silent_miss + the 3 implicit columns. A call that is implicit (implicit: true) is counted in its own columns and is not mixed into silent_miss. edge: there is an edge from the position of the call to the callee. uncertain: there is no edge, but there is an uncertainty at that position. silent_miss: there is neither an edge nor an uncertainty (the number to bring down first). extra: an edge that is not in the truth (not counted in the number of truth rows). extra_unprobed: an edge that is not in the truth and that the truth cannot have (the callee is a constructor with no probe; rivus-bench puts probes only in functions that have a body). It is not counted in extra. This measurement has no baseline (ratchet) yet.</p>"
  + "<details><summary>Trend by commit (\($kept | length) / \($all | length))</summary>"
  + (if ($all | length) == 0 then "<p class=\"sub\">Nothing is recorded yet.</p>" else "<p class=\"sub\">Runs of lines with the same numbers are left out (per language, a line whose numbers are the same as the line before; the first and the latest stay). All of them are in <a href=\"history.jsonl\">history.jsonl</a>.</p>"
      + "<table><thead><tr><th>rivus</th><th>rivus-bench</th><th>Language</th><th class=\"r\">Truth rows</th><th class=\"r\">edge</th><th class=\"r\">uncertain</th><th class=\"r\">silent_miss</th><th class=\"r\">extra</th><th class=\"r\">extra_unprobed</th><th class=\"r\">implicit: edge</th><th class=\"r\">implicit: uncertain</th><th class=\"r\">implicit: no edge</th></tr></thead><tbody>"
      + ([$kept[] | . as $x | $x.e as $e | {key: $x.l, value: $x.v} as $l
          | "<tr><td><code>" + ($e.calls.rivus | ca_sha | .[0:12] | ca_esc) + "</code></td><td><code>" + ($e.calls.rivus_bench | ca_sha | .[0:12] | ca_esc) + "</code></td><td>" + (.key | ca_esc) + "</td>"
            + ([("lines", "edge", "uncertain", "silent_miss", "extra", "extra_unprobed", "implicit_edge", "implicit_uncertain", "implicit_no_edge") as $k | "<td class=\"r\">" + (ca_n($l.value; $k) | tostring) + "</td>"] | join("")) + "</tr>"] | reverse | join(""))
      + "</tbody></table>"
    end)
  + "</details></div>";
