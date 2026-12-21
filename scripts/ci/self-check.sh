#!/usr/bin/env bash
# Judges the self-analysis (TestSelfAnalysisConverges: rivus analysing rivus) of a pull request against its base. Usage:
#   scripts/ci/self-check.sh <this run's stats.json> [<the base's stats.json>]
# A stats file is what the test writes (RIVUS_SELF_STATS_OUT): {"summary_elems": N, "functions": N, "passes": N, "seconds": S}.
# The base's file is the artifact `self-analysis` of the main run of the base commit; without it ("no base") only the limit is judged and nothing fails for the ratio.
# What it says and when it fails:
#   - summary_elems per function (summary_elems / functions) over SELF_MAX_PER_FUNC (50): fails. Only the user raises it (the number is here).
#     A stats file without a usable `functions` gives no per-function number: that fails too, so that the limit is never silently off.
#     The total summary_elems has no limit of its own: it is recorded and shown, and the 300 s clock of the test is its last stop.
#   - against the base: more than SELF_WARN_PERCENT (5) % more summary_elems is a warning: the body of the pull request says which function's summary grew and why;
#     more than SELF_FAIL_PERCENT (15) % fails, unless summary_elems per function (summary_elems / functions) did not grow (the code of rivus grew, not the work for each function),
#     or the user approved it: the file scripts/bench/self-approved/<PR_NUMBER>.json with {"pr": <number>, "max_elems": <N>, "reason": "..."} (only the user writes one,
#     as for scripts/bench/loosen.json). An approval covers up to its max_elems. Only the file of this pull request is read; a file whose "pr" differs from its name is invalid and fails.
#   - the time is written and never judged.
# When the base is an earlier run than the base commit (SELF_BASE_SHA, SELF_BASE_AHEAD: the commits main took after it), the ratio holds their changes too: the warning and the failure say so.
# The report goes to stdout (and to $GITHUB_STEP_SUMMARY when it is set), for the `## CI の測り` of the pull request body.
source "$(dirname "$0")/lib.sh"

cur=${1:?usage: self-check.sh <stats.json> [<base stats.json>]}
base=${2:-}
approved_dir=${SELF_APPROVED_DIR:-scripts/bench/self-approved}
approved="$approved_dir/${PR_NUMBER:-0}.json"
maxpf=${SELF_MAX_PER_FUNC:-50} warn=${SELF_WARN_PERCENT:-5} fail=${SELF_FAIL_PERCENT:-15}

num() { # num <file> <key>: a number of a stats file, or empty
  jq -r --arg k "$2" '.[$k] | select(type == "number")' "$1" 2>/dev/null || true
}
e=$(num "$cur" summary_elems) f=$(num "$cur" functions) s=$(num "$cur" seconds)
[ -n "$e" ] || die "$cur has no summary_elems"
be= bf= bs=
if [ -n "$base" ] && [ -f "$base" ]; then be=$(num "$base" summary_elems) bf=$(num "$base" functions) bs=$(num "$base" seconds); fi

# per <elems> <functions>: summary_elems per function, empty when the functions are unknown
per() { if [ -n "$2" ] && [ "$2" != 0 ]; then awk -v e="$1" -v f="$2" 'BEGIN { printf "%.2f", e / f }'; fi; }
pct() { awk -v a="$1" -v b="$2" 'BEGIN { printf "%.1f", (a - b) * 100 / b }'; }
gt() { awk -v a="$1" -v b="$2" 'BEGIN { exit !(a + 0 > b + 0) }'; }

pe=$(per "$e" "$f") bpe=
since=
if [ -n "${SELF_BASE_SHA:-}" ] && [ -n "${SELF_BASE_AHEAD:-}" ]; then since=" (base は直前の run の commit ${SELF_BASE_SHA}: その後 main に入った ${SELF_BASE_AHEAD} commit の変更も比に入っている)"; fi
status=0 notes=()
rep=("## 自己解析 (TestSelfAnalysisConverges)" "" "| | この PR | base | 比 |" "|---|---|---|---|")
if [ -n "$be" ] && [ "$be" != 0 ]; then
  bpe=$(per "$be" "$bf")
  r=$(pct "$e" "$be") rf=
  [ -n "$pe" ] && [ -n "$bpe" ] && rf=$(awk -v a="$pe" -v b="$bpe" 'BEGIN { printf "%.1f", (a / b - 1) * 100 }')
  rep+=("| summary_elems | $e | $be | ${r}% |" "| 関数の数 | ${f:-?} | ${bf:-?} | |" "| 関数あたり | ${pe:-?} | ${bpe:-?} | ${rf:+${rf}%} |" "| 時間(記録のみ) | ${s:-?} s | ${bs:-?} s | |")
  if gt "$r" "$warn"; then
    if [ -n "$rf" ] && ! gt "$rf" 0; then
      notes+=("summary_elems は ${r}% 増えたが関数あたりは増えていない(${rf}%): rivus のコードが増えた分で、1 関数あたりの仕事は増えていない。")
    else
      ok=
      if gt "$r" "$fail"; then
        ok=0 bad=
        if [ -f "$approved" ]; then
          if jq -e --argjson pr "${PR_NUMBER:-0}" '.pr == $pr' "$approved" >/dev/null 2>&1; then
            ok=$(jq -r --argjson e "$e" '[select(.max_elems >= $e)] | length' "$approved" 2>/dev/null || echo 0)
          else
            bad=1
          fi
        fi
        if [ -n "$bad" ]; then
          notes+=("FAIL: $approved は無効(ファイル名の番号と中身の pr が違う、または読めない)。")
          status=1
        elif [ "${ok:-0}" -gt 0 ]; then
          notes+=("summary_elems は ${r}% 増えた(${fail}% 超)が、$approved の承認がある。")
        else
          notes+=("FAIL: summary_elems は ${r}% 増え(${fail}% 超)、関数あたりも減っていない。ユーザーの承認が要る: 承認は $approved(ユーザーだけが書く)。止まって聞くこと。$since")
          status=1
        fi
      else
        notes+=("WARN: summary_elems は ${r}% 増えた(${warn}% 超)。PR 本文に、どの関数の summary が、なぜ増えたかを書くこと。$since")
      fi
    fi
  fi
else
  rep+=("| summary_elems | $e | base なし | |" "| 関数の数 | ${f:-?} | | |" "| 関数あたり | ${pe:-?} | | |" "| 時間(記録のみ) | ${s:-?} s | | |")
  notes+=("base の値が読めなかった(base の commit の main の CI の成果物 self-analysis がない): 比は見ず、上限だけ見る。")
  # not a failure, but not to be missed: the ratio was not watched
  rep=("> **⚠ base なし: 比(+5% / +15%)は見ていない。上限だけ判定した。**" "" "${rep[@]}")
fi
if [ -n "${SELF_BASE_NOTE:-}" ]; then notes+=("$SELF_BASE_NOTE"); fi
if [ -z "$pe" ]; then
  notes+=("FAIL: functions が無い(または 0)ので、関数あたりの summary_elems が出せず、上限 $maxpf を判定できない。")
  status=1
elif gt "$pe" "$maxpf"; then
  notes+=("FAIL: 関数あたりの summary_elems $pe が上限 $maxpf を超えた。上限はユーザーが上げる。")
  status=1
fi
rep+=("")
[ ${#notes[@]} -eq 0 ] || rep+=("${notes[@]/#/- }")
printf '%s\n' "${rep[@]}"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then printf '%s\n' "${rep[@]}" >>"$GITHUB_STEP_SUMMARY"; fi
exit "$status"
