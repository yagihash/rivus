#!/usr/bin/env bash
# Judges the self-analysis (TestSelfAnalysisConverges: rivus analysing rivus) of a pull request against its base. Usage:
#   scripts/ci/self-check.sh <this run's stats.json> [<the base's stats.json>]
# A stats file is what the test writes (RIVUS_SELF_STATS_OUT): {"summary_elems": N, "summary_sink_reaches": N, "functions": N, "passes": N, "func_timeouts": N, "seconds": S,
# "budget": N, "budget_exhausted": N, "budget_funcs": [name, ...], "adds_max_single_run": N,
# "adds_total": N, "reanalyses": N, "cell_paths_total": N,
# "uncertainties": N, "uncertainty_kinds": {kind: N, ...},
# "largest_summary": name, "largest_summary_elems": N, "largest_sink_summary": name, "largest_summary_sink_reaches": N}. budget is the work limit of one analysis.
# The base's file is the artifact `self-analysis` of the main run of the base commit; without it ("no base") only the limit is judged and nothing fails for the ratio.
# What it says and when it fails (the clock of the test judges nothing: it only stops a run that does not end):
#   - summary_elems, summary_sink_reaches (the ways from a parameter to a sink that the summaries hold) and adds_total (the work of the whole run: the same tree gives
#     the same number on any machine, which the time does not) are each judged against the base's alike, by the raw values: more than SELF_WARN_PERCENT (5) % more
#     is a warning, and the body of the pull request says which function it grew in and why; SELF_FAIL_PERCENT (50) % more, or above that, fails, and nothing approves
#     it. A value that per function (value / functions) did not grow neither warns nor fails: the code of rivus grew, not the work for each function.
#     Without the value in the base, its growth is not judged. The totals have no limit of their own: they are recorded and shown.
#     A stats file without one of the three fails, so that the judgement is never silently off.
#   - func_timeouts over 0 (the clock of one function cut it: the numbers then depend on the load of the machine) is a warning.
#   - summary_elems per function (summary_elems / functions) over SELF_MAX_PER_FUNC (50): fails. Only the user raises it (the number is here).
#     summary_sink_reaches per function has a limit of its own, SELF_MAX_SINKS_PER_FUNC (150); only the user raises it.
#     A stats file without a usable `functions` gives no per-function number: that fails too, so that the limits are never silently off.
#   - the time is written and never judged.
#   - largest_summary_elems and largest_summary_sink_reaches (the largest function of each, shown with its name): SELF_LARGEST_WARN_PERCENT (50) % more than the base's,
#     or above that, is a warning and never fails: the body of the pull request says which function grew and why. The limits per function are averages, which one
#     function hardly moves. The two numbers are compared whichever function holds them. Without the value in the base (or in this run) it is not judged.
#   - adds_total, reanalyses and cell_paths_total are shown with the base's and the ratio, "-" where the base has none; reanalyses and cell_paths_total are never judged.
#   - uncertainties (the entries of the report's list) is one row, with the base's and the ratio as above, and the five kinds with the most entries of this run; never judged.
#   - budget_exhausted, func_timeouts and adds_max_single_run (with its share of budget) are shown beside the base's and never judged.
#     budget_exhausted over 0 (a summary may miss flows) is a GitHub ::warning with the names of the cut functions, and never fails.
#   - the functions that grew: <stats dir>/self-funcs.json ({"functions": [{"func", "adds", "summary_elems", "summary_sink_reaches"}, ...]}, every function of the run)
#     against the base's file of that name. For each of the three, the ten functions with the largest increase, "new" for one the base does not have; never judged.
#     Without the file, here or in the base, the report says so.
# When the base is an earlier run than the base commit (SELF_BASE_SHA, SELF_BASE_AHEAD: the commits main took after it), the ratio holds their changes too: the warning and the failure say so.
# The report goes to stdout, to self-check.md beside the stats (and to $GITHUB_STEP_SUMMARY when it is set), for the `## CI measurements` of the pull request body.
source "$(dirname "$0")/lib.sh"

cur=${1:?usage: self-check.sh <stats.json> [<base stats.json>]}
base=${2:-}
maxpf=${SELF_MAX_PER_FUNC:-50} warn=${SELF_WARN_PERCENT:-5} fail=${SELF_FAIL_PERCENT:-50}
# The sink reaches have far more per function than the elements: 96.02 when this limit was set, so it is 150, about 1.56 times that.
maxsinkpf=${SELF_MAX_SINKS_PER_FUNC:-150}
largewarn=${SELF_LARGEST_WARN_PERCENT:-50}

num() { # num <file> <key>: a number of a stats file, or empty
  jq -r --arg k "$2" '.[$k] | select(type == "number")' "$1" 2>/dev/null || true
}
e=$(num "$cur" summary_elems) f=$(num "$cur" functions) s=$(num "$cur" seconds)
[ -n "$e" ] || die "$cur has no summary_elems"
sk=$(num "$cur" summary_sink_reaches)
[ -n "$sk" ] || die "$cur has no summary_sink_reaches"
n=$(num "$cur" adds_total) bn=
x=$(num "$cur" budget_exhausted) t=$(num "$cur" func_timeouts) a=$(num "$cur" adds_max_single_run) l=$(num "$cur" budget)
be= bsk= bf= bs= bx= bt= ba= bl=
if [ -n "$base" ] && [ -f "$base" ]; then
  be=$(num "$base" summary_elems) bsk=$(num "$base" summary_sink_reaches) bf=$(num "$base" functions) bs=$(num "$base" seconds)
  bn=$(num "$base" adds_total)
  bx=$(num "$base" budget_exhausted) bt=$(num "$base" func_timeouts) ba=$(num "$base" adds_max_single_run) bl=$(num "$base" budget)
fi

# per <elems> <functions>: summary_elems per function, empty when the functions are unknown
per() { if [ -n "$2" ] && [ "$2" != 0 ]; then awk -v e="$1" -v f="$2" 'BEGIN { printf "%.2f", e / f }'; fi; }
pct() { awk -v a="$1" -v b="$2" 'BEGIN { printf "%.1f", (a - b) * 100 / b }'; }
# over <elems> <functions> <limit>: whether elems / functions is over the limit, by the raw value (not the 2-digit one that is shown)
over() { awk -v e="$1" -v f="$2" -v m="$3" 'BEGIN { exit !(e / f > m + 0) }'; }
gt() { awk -v a="$1" -v b="$2" 'BEGIN { exit !(a + 0 > b + 0) }'; }
# adds <adds_max_single_run> <budget>: the count, with its share of the work limit when the limit is known
adds() {
  if [ -z "$1" ]; then echo '?'; elif [ -z "$2" ] || [ "$2" = 0 ]; then echo "$1"; else awk -v a="$1" -v l="$2" 'BEGIN { printf "%d (%.1f%% of %d)", a, a * 100 / l, l }'; fi
}

# above <value> <of> <percent>: whether value is more than percent % of of, by the raw values
above() { awk -v a="$1" -v b="$2" -v p="$3" 'BEGIN { exit !(a * 100 > b * p) }'; }

# func_name <file> <key>: a function name of a stats file, in backquotes, or empty. It is text of the analysed code: no control character and
# no backquote goes into the report or the log, and a | is escaped so that it does not end a cell of the table.
func_name() {
  jq -r --arg k "$2" '.[$k] | select(type == "string" and . != "") | "`" + gsub("[[:cntrl:]`]"; "") + "`" | gsub("\\|"; "\\|")' "$1" 2>/dev/null || true
}
# at_least <value> <of> <percent>: whether value is percent % of of or more, by the raw values
at_least() { awk -v a="$1" -v b="$2" -v p="$3" 'BEGIN { exit !(a * 100 >= b * p) }'; }

table="Functions that grew the most"
see=" The table \"$table\" of this report lists them."
cause="A common cause: a field added to an analysis setting or to the type of a large table can make the same function be analysed one more round."

pe=$(per "$e" "$f") bpe= psk=$(per "$sk" "$f") bpsk=
since=
if [ -n "${SELF_BASE_SHA:-}" ] && [ -n "${SELF_BASE_AHEAD:-}" ]; then since=" (base is the commit ${SELF_BASE_SHA} of the previous run: the changes of the ${SELF_BASE_AHEAD} commits that entered main after it are in the ratio too)"; fi
status=0 notes=()

# per_ratio <value> <base>: the change of value per function against the base's, in percent, by the raw counts; empty without both numbers of functions
per_ratio() {
  if [ -n "$f" ] && [ -n "$bf" ] && gt "$f" 0 && gt "$bf" 0 && gt "$2" 0; then
    awk -v a="$1" -v f="$f" -v b="$2" -v g="$bf" 'BEGIN { printf "%.1f", (a * g / (f * b) - 1) * 100 }'
  fi
}
# growth <name> <value> <base> [<hint>]: judges a value against the base's
growth() {
  local name=$1 r rf
  above "$2" "$3" $((100 + warn)) || return 0
  r=$(awk -v a="$2" -v b="$3" 'BEGIN { printf "%.2f", (a - b) * 100 / b }')
  rf=$(per_ratio "$2" "$3")
  # rf is rounded, so whether the value per function grew is judged by the counts
  if [ -n "$rf" ] && [ $(($2 * bf)) -le $(($3 * f)) ]; then
    notes+=("$name grew by ${r}% but per function did not (${rf}%): rivus's own code grew, not the work for each function.")
  elif at_least "$2" "$3" $((100 + fail)); then
    notes+=("FAIL: $name grew by ${r}% (${fail}% or more): base $3, now $2. Treat it as an accident: fix it, or split the pull request.${4:-}$see$since")
    status=1
  else
    notes+=("WARN: $name grew by ${r}% (over ${warn}%): base $3, now $2. Say in the PR body which function it grew in, and why.${4:-}$see$since")
  fi
}
# ratio <value> <base>: the change in percent, empty without a base to divide by
ratio() { if [ -n "$2" ] && gt "$2" 0; then echo "$(pct "$1" "$2")%"; fi; }
# percent <number>: with its sign of percent, empty for no number
percent() { if [ -n "$1" ]; then echo "$1%"; fi; }

rep=("## Self-analysis (TestSelfAnalysisConverges)" "" "| | this PR | base | ratio |" "|---|---|---|---|")
if [ -n "$be" ] && [ "$be" != 0 ]; then
  bpe=$(per "$be" "$bf")
  if [ -n "$bsk" ]; then bpsk=$(per "$bsk" "$bf"); fi
  rep+=("| summary_elems | $e | $be | $(ratio "$e" "$be") |" "| summary_sink_reaches | $sk | ${bsk:--} | $(ratio "$sk" "$bsk") |" "| functions | ${f:-?} | ${bf:-?} | |"
    "| per function | ${pe:-?} | ${bpe:-?} | $(percent "$(per_ratio "$e" "$be")") |" "| sink reaches per function | ${psk:-?} | ${bpsk:--} | $(percent "$(per_ratio "$sk" "${bsk:-0}")") |" "| time (recorded only) | ${s:-?} s | ${bs:-?} s | |")
  growth summary_elems "$e" "$be"
  if [ -n "$bsk" ] && [ "$bsk" != 0 ]; then
    growth summary_sink_reaches "$sk" "$bsk"
  else
    notes+=("The base has no summary_sink_reaches (or 0): its growth (+${warn}% / +${fail}%) was not judged.")
  fi
else
  rep+=("| summary_elems | $e | no base | |" "| summary_sink_reaches | $sk | no base | |" "| functions | ${f:-?} | | |" "| per function | ${pe:-?} | | |" "| sink reaches per function | ${psk:-?} | | |" "| time (recorded only) | ${s:-?} s | | |")
  notes+=("The base's values could not be read (the main CI run of the base commit has no self-analysis artifact): the ratios are not judged, only the limits.")
  # not a failure, but not to be missed: the ratio was not watched
  rep=("> **⚠ no base: the ratios (summary_elems, summary_sink_reaches and adds_total +${warn}% / +${fail}%) were not judged. Only the limits were.**" "" "${rep[@]}")
fi
# the rows of the limits end the table, with a base or without one (the base column is then empty)
cbx= cbt= cba=
if [ -n "$be" ] && [ "$be" != 0 ]; then cbx=${bx:-?} cbt=${bt:-?} cba=$(adds "$ba" "$bl"); fi
rep+=("| budget_exhausted | ${x:-?} | $cbx | |" "| func_timeouts | ${t:-?} | $cbt | |" "| adds_max_single_run | $(adds "$a" "$l") | $cba | |")
for k in adds_total reanalyses cell_paths_total; do
  v=$(num "$cur" "$k") bv= r=
  if [ -n "$base" ] && [ -f "$base" ]; then bv=$(num "$base" "$k"); fi
  if [ -n "$v" ] && [ -n "$bv" ] && [ "$bv" != 0 ]; then r="$(pct "$v" "$bv")%"; fi
  rep+=("| $k | ${v:-?} | ${bv:--} | ${r:--} |")
done
u=$(num "$cur" uncertainties) bu= r=
if [ -n "$base" ] && [ -f "$base" ]; then bu=$(num "$base" uncertainties); fi
if [ -n "$u" ] && [ -n "$bu" ] && [ "$bu" != 0 ]; then r="$(pct "$u" "$bu")%"; fi
# the five largest kinds, ties by name; a name that is not a plain identifier is left out, so that it cannot break the table
top=$(jq -r '.uncertainty_kinds // {} | to_entries | map(select((.value | type) == "number" and (.key | test("\\A[a-z0-9_]+\\z"))))
  | sort_by(-.value, .key) | .[:5] | map("\(.key) \(.value)") | join(", ")' "$cur" 2>/dev/null || true)
rep+=("| uncertainties | ${u:-?}${top:+ ($top)} | ${bu:--} | ${r:--} |")
# the largest function of each size, with its name: one row each, and only a warning for its growth
for k in largest_summary_elems:largest_summary largest_summary_sink_reaches:largest_sink_summary; do
  key=${k%:*} namekey=${k#*:}
  v=$(num "$cur" "$key") vn=$(func_name "$cur" "$namekey") bv= bvn= r=
  if [ -n "$base" ] && [ -f "$base" ]; then bv=$(num "$base" "$key") bvn=$(func_name "$base" "$namekey"); fi
  if [ -z "$v" ]; then
    notes+=("This run has no $key: its growth (+${largewarn}%) was not judged.")
  elif [ -z "$bv" ] || [ "$bv" = 0 ]; then
    notes+=("The base has no $key: its growth (+${largewarn}%) was not judged.")
  else
    r="$(pct "$v" "$bv")%"
    if at_least "$v" "$bv" $((100 + largewarn)); then
      notes+=("WARN: $key grew by ${r} (${largewarn}% or more): base $bv ${bvn:-(no name)}, now $v ${vn:-(no name)}. Say in the PR body which function grew, and why.$see$since")
    fi
  fi
  rep+=("| $key | ${v:-?}${vn:+ $vn} | ${bv:--}${bvn:+ $bvn} | ${r:--} |")
done
cut=
if [ -n "$x" ] && gt "$x" 0; then
  # the names are text of the analysed code: no control character and no backquote goes into the report or the log
  names=$(jq -r '[.budget_funcs // [] | .[] | strings | "`" + gsub("[[:cntrl:]`]"; "") + "`"] | join(", ")' "$cur") || die "$cur: budget_funcs cannot be read"
  cut="budget_exhausted is $x: the work limit cut the analysis of these functions, and their summaries may miss flows: ${names:-(no name recorded)}"
  notes+=("WARN: $cut")
fi
if [ -z "$n" ]; then
  notes+=("FAIL: adds_total is missing, so its growth cannot be judged.")
  status=1
elif [ -z "$bn" ] || [ "$bn" = 0 ]; then
  notes+=("The base has no adds_total: its growth (+${warn}% / +${fail}%) was not judged.")
else
  growth adds_total "$n" "$bn" " $cause"
fi
clock=
if [ -n "$t" ] && gt "$t" 0; then
  clock="func_timeouts is $t: the clock cut functions, so adds_total, summary_elems and summary_sink_reaches depend on the load of the machine"
  notes+=("WARN: $clock")
fi
if [ -n "${SELF_BASE_NOTE:-}" ]; then notes+=("$SELF_BASE_NOTE"); fi
if [ -z "$pe" ]; then
  notes+=("FAIL: functions is missing (or 0), so summary_elems and summary_sink_reaches per function cannot be computed and their limits ($maxpf, $maxsinkpf) cannot be judged.")
  status=1
else
  if over "$e" "$f" "$maxpf"; then
    notes+=("FAIL: summary_elems per function $pe is over the limit $maxpf. Only the user raises the limit.")
    status=1
  fi
  if over "$sk" "$f" "$maxsinkpf"; then
    notes+=("FAIL: summary_sink_reaches per function $psk is over the limit $maxsinkpf. Only the user raises the limit.")
    status=1
  fi
fi
# the functions that grew, folded: the warnings above point here
funcs=$(dirname "$cur")/self-funcs.json basefuncs=
if [ -n "$base" ]; then basefuncs=$(dirname "$base")/self-funcs.json; fi
# sizes <file>: whether it is a file of per-function sizes
sizes() { jq -e '.functions | type == "array" and length > 0 and all(.[]; (.func | type) == "string" and ([.adds, .summary_elems, .summary_sink_reaches] | all(type == "number")))' "$1" >/dev/null 2>&1; }
grew=()
if ! sizes "$funcs"; then
  grew+=("The functions that grew are not listed: this run has no per-function numbers (self-funcs.json is missing or cannot be read).")
elif [ -z "$basefuncs" ] || ! sizes "$basefuncs"; then
  grew+=("The functions that grew are not listed: the base has no per-function numbers (self-funcs.json is missing or cannot be read).")
else
  grew+=("<details><summary>$table</summary>" "")
  for k in adds summary_elems summary_sink_reaches; do
    # a name is text of the analysed code: cleaned as func_name does
    rows=$(jq -r --arg k "$k" --slurpfile base "$basefuncs" '
      ($base[0].functions | map({key: .func, value: .[$k]}) | from_entries) as $b
      | [.functions[] | {func, now: .[$k], old: $b[.func]} | .by = .now - (.old // 0) | select(.by > 0)]
      | sort_by(-.by, .func) | .[:10][]
      | "| `\(.func | gsub("[[:cntrl:]`]"; "") | gsub("\\|"; "\\|"))` | \(.now) | \(.old // "new") | +\(.by) |"' "$funcs") || die "$funcs: the functions that grew cannot be listed"
    if [ -z "$rows" ]; then
      grew+=("No function grew in $k." "")
    else
      grew+=("| $k: function | this PR | base | increase |" "|---|---|---|---|" "$rows" "")
    fi
  done
  grew+=("</details>")
fi
rep+=("" "${grew[@]}")
rep+=("")
[ ${#notes[@]} -eq 0 ] || rep+=("${notes[@]/#/- }")
printf '%s\n' "${rep[@]}"
# the annotation of GitHub Actions; % is its escape character
for w in "$cut" "$clock"; do
  if [ -n "$w" ]; then printf '::warning title=self-analysis::%s\n' "${w//%/%25}"; fi
done
# next to the stats, which the artifact `self-analysis` holds: scripts/bench/from-ci.sh puts the report, with the ratio, into the block of the pull request body
printf '%s\n' "${rep[@]}" >"$(dirname "$cur")/self-check.md"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then printf '%s\n' "${rep[@]}" >>"$GITHUB_STEP_SUMMARY"; fi
exit "$status"
