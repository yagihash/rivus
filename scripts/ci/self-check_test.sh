#!/usr/bin/env bash
# Tests scripts/ci/self-check.sh: the judgement of the self-analysis against the base (warn, fail, per function, limits, no base). Usage: scripts/ci/self-check_test.sh
source "$(dirname "$0")/lib.sh"
d=$(mktemp -d "$TMP_DIR/self-check-test.XXXXXX")
trap 'rm -rf "$d"' EXIT
mk() { printf '{"summary_elems": %s, "summary_sink_reaches": 2000, "functions": %s, "passes": 5, "seconds": 80, "adds_total": 1000000}\n' "$2" "$3" >"$d/$1.json"; }
n=0
# want <exit status> <text in the output or ''> <label> <env...> -- <args...>
want() {
  local code=$1 text=$2 label=$3 out rc=0
  shift 3
  out=$(env "$@" 2>&1) || rc=$?
  [ "$rc" -eq "$code" ] || die "$label: exit $rc, want $code: $out"
  case "$out" in *"$text"*) ;; *) die "$label: no '$text' in: $out" ;; esac
  n=$((n + 1))
}
S=scripts/ci/self-check.sh
mk base 100000 4000
mk same 102000 4000
out=$($S "$d/same.json" "$d/base.json"); case "$out" in *WARN*) die "2% warned" ;; esac; n=$((n + 1))
mk warn 108000 4000;   want 0 "WARN" "+8% warns" $S "$d/warn.json" "$d/base.json"
mk over 204000 4000;   want 1 "is over the limit" "over 50 per function fails without a base" $S "$d/over.json"
mk edge 200000 4000;   want 0 "no base" "exactly 50 per function passes" $S "$d/edge.json"
mk tiny 200010 4000;   want 1 "is over the limit" "50.0025 per function fails (the raw value is judged, not the rounded one)" $S "$d/tiny.json"
mk huge 300000 6000;   want 0 "no base" "a large total passes while per function is under 50" $S "$d/huge.json"
printf '{"summary_elems": 1000, "summary_sink_reaches": 2000, "seconds": 1}\n' >"$d/nofn.json"; want 1 "functions is missing" "no functions fails" $S "$d/nofn.json"
mk zero 1000 0;        want 1 "functions is missing" "zero functions fails" $S "$d/zero.json"
mk fine 150000 4000;   want 0 "no base" "no base: only the limit" $S "$d/fine.json" "$d/missing.json"
# no base: the first line of the report is the notice, and it does not fail
out=$($S "$d/fine.json" "$d/missing.json"); [ "$(head -1 <<<"$out")" = "> **⚠ no base: the ratios (summary_elems, summary_sink_reaches and adds_total +5% / +50%) were not judged. Only the limits were.**" ] || die "no base: not on top: $out"; n=$((n + 1))
# the report, with the ratio, is kept beside the stats (the artifact holds it for from-ci.sh)
$S "$d/warn.json" "$d/base.json" >/dev/null; grep -qF '| summary_elems | 108000 | 100000 | 8.0% |' "$d/self-check.md" || die "the report is not beside the stats"; n=$((n + 1))
# the note of a base taken from an earlier run is in the report
want 0 "run 9 (commit abc)" "the note of the base" SELF_BASE_NOTE="run 9 (commit abc)" $S "$d/same.json" "$d/base.json"

# the base of an earlier run: the warning and the failure say how many commits are in between
want 0 "the 3 commits that entered main after it" "warn names the commits since the base" SELF_BASE_SHA=bbb SELF_BASE_AHEAD=3 $S "$d/warn.json" "$d/base.json"
mk big 150000 4000
want 1 "the 3 commits that entered main after it" "fail names the commits since the base" SELF_BASE_SHA=bbb SELF_BASE_AHEAD=3 $S "$d/big.json" "$d/base.json"

# the limits: the rows beside the base's, and a warning with the names (never a failure) only when the work limit cut a function
cuts() { printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000, "seconds": 80, "adds_total": 1000000, "budget": 400000, "budget_exhausted": %s, "budget_funcs": %s, "func_timeouts": %s, "adds_max_single_run": %s}\n' "$2" "$3" "$4" "$5" >"$d/$1.json"; }
cuts whole 0 null 0 100000
cuts cut 2 '["p.analyzeOnce", "(*p.T).a%b\n::error::x`"]' 1 400004
out=$($S "$d/whole.json" "$d/cut.json") || die "no cut: $out"
for row in '| budget_exhausted | 0 | 2 | |' '| func_timeouts | 0 | 1 | |' '| adds_max_single_run | 100000 (25.0% of 400000) | 400004 (100.0% of 400000) | |'; do
  grep -qxF "$row" <<<"$out" || die "no cut: no row '$row' in: $out"
done
case "$out" in *::warning*|*WARN*) die "no cut: warned: $out" ;; esac
out=$($S "$d/cut.json" "$d/whole.json") || die "a cut function failed the check: $out"
for row in '| budget_exhausted | 2 | 0 | |' '| func_timeouts | 1 | 0 | |' '| adds_max_single_run | 400004 (100.0% of 400000) | 100000 (25.0% of 400000) | |'; do
  grep -qxF "$row" <<<"$out" || die "cut: no row '$row' in: $out"
done
grep -qF -- '- WARN: budget_exhausted is 2' "$d/self-check.md" || die "cut: no note in the report"
grep -qF '`p.analyzeOnce`, `(*p.T).a%b::error::x`' "$d/self-check.md" || die "cut: no names in the report: $out"
grep -q '^::warning title=self-analysis::budget_exhausted is 2.*`p.analyzeOnce`, `(\*p.T).a%25b::error::x`$' <<<"$out" || die "cut: no warning on one line: $out"
# a base from before these values, and no base at all
out=$($S "$d/cut.json" "$d/base.json") || die "old base: $out"
grep -qxF '| budget_exhausted | 2 | ? | |' <<<"$out" && grep -qxF '| adds_max_single_run | 400004 (100.0% of 400000) | ? | |' <<<"$out" || die "old base: $out"
grep -qF -- '- WARN: func_timeouts is 1: the clock cut functions' <<<"$out" && grep -q '^::warning title=self-analysis::func_timeouts is 1' <<<"$out" || die "func_timeouts: no warning: $out"
out=$($S "$d/cut.json") || die "cut without a base: $out"
grep -qxF '| budget_exhausted | 2 |  | |' <<<"$out" && grep -q '^::warning ' <<<"$out" || die "cut without a base: $out"
n=$((n + 4))

# the work of the whole run: beside the base's with the ratio, "-" for a base without it or without any base, and never judged
work() { printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000, "seconds": 80, "adds_total": %s, "reanalyses": %s, "cell_paths_total": %s}\n' "$2" "$3" "$4" >"$d/$1.json"; }
work before 9101593 20000 500000
work after 10836619 19000 1000000
out=$($S "$d/after.json" "$d/before.json" 2>&1) || die "+19% more work failed: $out"
for row in '| adds_total | 10836619 | 9101593 | 19.1% |' '| reanalyses | 19000 | 20000 | -5.0% |' '| cell_paths_total | 1000000 | 500000 | 100.0% |'; do
  grep -qxF "$row" "$d/self-check.md" || die "work: no row '$row' in: $out"
done
case "$out" in *"WARN: adds_total grew by 19.06%"*) ;; *) die "work: not judged: $out" ;; esac
printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000, "seconds": 80}\n' >"$d/oldbase.json"
for b in "$d/oldbase.json" "$d/missing.json"; do
  out=$($S "$d/after.json" "$b") || die "work, base $b: $out"
  for row in '| adds_total | 10836619 | - | - |' '| reanalyses | 19000 | - | - |' '| cell_paths_total | 1000000 | - | - |'; do
    grep -qxF "$row" <<<"$out" || die "work, base $b: no row '$row' in: $out"
  done
done
n=$((n + 3))

# the uncertainties: one row with the total and the five largest kinds (ties by name), beside the base's total, never judged
unc() { printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000, "adds_total": 1000000, "uncertainties": %s, "uncertainty_kinds": %s}\n' "$2" "$3" >"$d/$1.json"; }
unc few 100 '{"a": 100}'
unc many 250 '{"f": 5, "b": 60, "a": 60, "c": 100, "e": 10, "d": 14, "x|y": 900}'
out=$($S "$d/many.json" "$d/few.json") || die "more uncertainties failed the check: $out"
grep -qxF '| uncertainties | 250 (c 100, a 60, b 60, d 14, e 10) | 100 | 150.0% |' <<<"$out" || die "uncertainties: no row in: $out"
case "$out" in *WARN*|*FAIL*) die "uncertainties: judged: $out" ;; esac
out=$($S "$d/few.json" "$d/base.json") || die "uncertainties, old base: $out"
grep -qxF '| uncertainties | 100 (a 100) | - | - |' <<<"$out" || die "uncertainties, old base: $out"
out=$($S "$d/base.json") || die "stats without uncertainties: $out"
grep -qxF '| uncertainties | ? | - | - |' <<<"$out" || die "stats without uncertainties: $out"
n=$((n + 3))

# summary_elems, summary_sink_reaches and adds_total: judged alike against the base, each on its own (the other two do not move)
val() { # val <file> <key> <value> <functions>: stats in which <key> is <value> and the other two judged values are those of g100
  jq -n --arg k "$2" --argjson v "$3" --argjson f "$4" '{summary_elems: 100000, summary_sink_reaches: 100000, adds_total: 100000, functions: $f} | .[$k] = $v' >"$d/$1.json"
}
val g100 adds_total 100000 4000
for k in summary_elems summary_sink_reaches adds_total; do
  val at5 $k 105000 4000; val over5 $k 105001 4000; val under50 $k 149999 4000; val at50 $k 150000 4000; val grown $k 160000 6400; val more $k 160000 6399; val some $k 108000 5000
  out=$($S "$d/at5.json" "$d/g100.json") || die "$k: exactly +5% failed: $out"
  case "$out" in *WARN*|*FAIL*) die "$k: exactly +5% judged: $out" ;; esac; n=$((n + 1))
  want 0 "WARN: $k grew by 5.00% (over 5%): base 100000, now 105001. Say in the PR body which function it grew in, and why." "$k: just over +5% warns" $S "$d/over5.json" "$d/g100.json"
  want 0 "WARN: $k grew by 50.00% (over 5%)" "$k: +49.999% only warns" $S "$d/under50.json" "$d/g100.json"
  want 1 "FAIL: $k grew by 50.00% (50% or more): base 100000, now 150000. Treat it as an accident: fix it, or split the pull request." "$k: exactly +50% fails" $S "$d/at50.json" "$d/g100.json"
  out=$($S "$d/grown.json" "$d/g100.json") || die "$k: +60% with the same per function failed: $out"
  case "$out" in *WARN*|*FAIL*) die "$k: +60% with the same per function judged: $out" ;; esac
  case "$out" in *"$k grew by 60.00% but per function did not"*) ;; *) die "$k: no note of the same per function: $out" ;; esac; n=$((n + 1))
  want 1 "FAIL: $k grew by 60.00%" "$k: +60% with a little more per function fails" $S "$d/more.json" "$d/g100.json"
  out=$($S "$d/some.json" "$d/g100.json") || die "$k: less per function failed: $out"
  case "$out" in *WARN*) die "$k: less per function warned: $out" ;; esac; n=$((n + 1))
  # a file that approves a growth of the old form changes nothing
  mkdir -p "$d/cwd/scripts/bench/self-approved"
  echo '{"pr": 7, "max_elems": 999999999, "max_sink_reaches": 999999999, "max_adds": 999999999, "reason": "x"}' >"$d/cwd/scripts/bench/self-approved/7.json"
  want 1 "FAIL: $k grew" "$k: an approval file does not let +50% pass" PR_NUMBER=7 bash -c 'cd "$1" && "$2" "$3" "$4"' _ "$d/cwd" "$PWD/$S" "$d/at50.json" "$d/g100.json"
done
# the total of adds_total has no limit: a large one passes without a base, and against a base it did not grow much over
val huge adds_total 14000001 4000; val hugebase adds_total 13500000 4000
out=$($S "$d/huge.json") || die "a large adds_total failed without a base: $out"
case "$out" in *WARN*|*FAIL*) die "a large adds_total judged without a base: $out" ;; esac; n=$((n + 1))
want 0 "| adds_total | 14000001 | 13500000 | 3.7% |" "a large adds_total that grew little passes" $S "$d/huge.json" "$d/hugebase.json"
printf '{"summary_elems": 100000, "summary_sink_reaches": 100000, "functions": 4000}\n' >"$d/noadds.json"
want 0 "The base has no adds_total: its growth (+5% / +50%) was not judged" "a base without adds_total" $S "$d/g100.json" "$d/noadds.json"
want 1 "adds_total is missing" "stats without adds_total fail" $S "$d/noadds.json"
want 1 "analysed one more round" "the failure of the work names the common cause" $S "$d/at50.json" "$d/g100.json"

# the limits per function of summary_sink_reaches, and a base or a run without it
reach() { printf '{"summary_elems": 100000, "summary_sink_reaches": %s, "functions": %s, "adds_total": 1000000}\n' "$2" "$3" >"$d/$1.json"; }
reach r100 2000 4000; reach r120 2400 4000
want 0 "WARN" "+20% sink reaches warns" $S "$d/r120.json" "$d/r100.json"
grep -qxF '| summary_sink_reaches | 2400 | 2000 | 20.0% |' "$d/self-check.md" && grep -qxF '| sink reaches per function | 0.60 | 0.50 | 20.0% |' "$d/self-check.md" || die "sink reaches: no rows: $(cat "$d/self-check.md")"; n=$((n + 1))
reach rat 600000 4000; reach rover 600001 4000
want 0 "no base" "exactly 150 sink reaches per function passes" $S "$d/rat.json"
want 1 "summary_sink_reaches per function 150.00 is over the limit 150" "over 150 sink reaches per function fails" $S "$d/rover.json"
want 0 "no base" "the limit of summary_elems does not apply to sink reaches" SELF_MAX_PER_FUNC=30 $S "$d/rat.json"
printf '{"summary_elems": 100000, "functions": 4000, "adds_total": 1000000}\n' >"$d/noreach.json"
want 1 "has no summary_sink_reaches" "stats without summary_sink_reaches fail" $S "$d/noreach.json"
want 0 "The base has no summary_sink_reaches" "a base without it: the growth is said to be not judged" $S "$d/r120.json" "$d/noreach.json"
grep -qxF '| summary_sink_reaches | 2400 | - |  |' "$d/self-check.md" || die "sink reaches, old base: $(cat "$d/self-check.md")"; n=$((n + 1))

# the largest function of each size: named beside the base's, a warning from +50% (never a failure), whichever function holds it
large() { printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000, "adds_total": 1000000, "largest_summary": "%s", "largest_summary_elems": %s, "largest_sink_summary": "%s", "largest_summary_sink_reaches": %s}\n' "$2" "$3" "$4" "$5" >"$d/$1.json"; }
large l0 p.a 1000 p.s 2000
large l499 p.a 1499 p.s 2999
large l500 p.a 1500 p.s 2000
large ls500 p.a 1000 p.s 3000
large moved p.b 1600 p.t 2000
out=$($S "$d/l499.json" "$d/l0.json") || die "largest +49.9%: $out"
case "$out" in *WARN*) die "largest: 49.9% warned: $out" ;; esac
grep -qxF '| largest_summary_elems | 1499 `p.a` | 1000 `p.a` | 49.9% |' <<<"$out" && grep -qxF '| largest_summary_sink_reaches | 2999 `p.s` | 2000 `p.s` | 50.0% |' <<<"$out" || die "largest: no rows: $out"
want 0 'WARN: largest_summary_elems grew by 50.0% (50% or more): base 1000 `p.a`, now 1500 `p.a`' "exactly +50% elements warns" $S "$d/l500.json" "$d/l0.json"
want 0 'WARN: largest_summary_sink_reaches grew by 50.0% (50% or more): base 2000 `p.s`, now 3000 `p.s`' "exactly +50% sink reaches warns" $S "$d/ls500.json" "$d/l0.json"
want 0 'base 1000 `p.a`, now 1600 `p.b`' "the largest is another function" $S "$d/moved.json" "$d/l0.json"
want 0 "The base has no largest_summary_elems: its growth (+50%) was not judged" "a base without the value" $S "$d/l500.json" "$d/base.json"
grep -qxF '| largest_summary_sink_reaches | 2000 `p.s` | - | - |' "$d/self-check.md" || die "largest, old base: $(cat "$d/self-check.md")"
want 0 "The base has no largest_summary_sink_reaches" "no base at all" $S "$d/l500.json"
want 0 "This run has no largest_summary_elems" "a run without the value" $S "$d/base.json" "$d/l0.json"
large odd 'p.a|b`c\n::error::x\u001b[31m%' 1500 p.s 2000
out=$($S "$d/odd.json" "$d/l0.json") || die "odd name: $out"
grep -qxF '| largest_summary_elems | 1500 `p.a\|bc::error::x[31m%` | 1000 `p.a` | 50.0% |' <<<"$out" || die "odd name: no row: $out"
grep -q '^::error' <<<"$out" && die "odd name: a line of its own: $out"
n=$((n + 3))

# the functions that grew: the largest increases first, a function the base lacks is "new", one that shrank or stayed is not listed, and a warning points at the table
mkdir -p "$d/fc" "$d/fb"
cp "$d/warn.json" "$d/fc/s.json"; cp "$d/base.json" "$d/fb/s.json"
fn() { printf '{"func": "%s", "adds": %s, "summary_elems": %s, "summary_sink_reaches": %s}' "$@"; }
printf '{"functions": [%s, %s, %s, %s, %s]}\n' "$(fn p.grew 500 10 1)" "$(fn p.shrank 5 10 1)" "$(fn p.same 70 10 1)" "$(fn 'p.new|`x\n::error::y' 900 10 1)" "$(fn p.small 11 10 1)" >"$d/fc/self-funcs.json"
printf '{"functions": [%s, %s, %s, %s]}\n' "$(fn p.grew 100 10 1)" "$(fn p.shrank 50 10 1)" "$(fn p.same 70 10 1)" "$(fn p.small 10 30 1)" >"$d/fb/self-funcs.json"
out=$($S "$d/fc/s.json" "$d/fb/s.json") || die "grew: $out"
got=$(sed -n '/^| adds: function/,/^$/p' "$d/fc/self-check.md")
[ "$got" = '| adds: function | this PR | base | increase |
|---|---|---|---|
| `p.new\|x::error::y` | 900 | new | +900 |
| `p.grew` | 500 | 100 | +400 |
| `p.small` | 11 | 10 | +1 |' ] || die "grew: adds rows: $got"
got=$(sed -n '/^| summary_elems: function/,/^$/p' "$d/fc/self-check.md")
[ "$got" = '| summary_elems: function | this PR | base | increase |
|---|---|---|---|
| `p.new\|x::error::y` | 10 | new | +10 |' ] || die "grew: elems rows: $got"
grep -qF -- '- WARN: summary_elems grew' <<<"$out" && grep -qF 'The table "Functions that grew the most" of this report lists them.' <<<"$out" && grep -qF '<summary>Functions that grew the most</summary>' <<<"$out" || die "grew: the warning does not point at the table: $out"
n=$((n + 1))
# only ten rows; nothing grew is said
jq -n '{functions: [range(12) | {func: "p.f\(100 + .)", adds: (. + 1), summary_elems: 1, summary_sink_reaches: 1}]}' >"$d/fc/self-funcs.json"
jq -n '{functions: [range(12) | {func: "p.f\(100 + .)", adds: 0, summary_elems: 1, summary_sink_reaches: 1}]}' >"$d/fb/self-funcs.json"
out=$($S "$d/fc/s.json" "$d/fb/s.json") || die "ten: $out"
[ "$(grep -c '^| `p\.f' <<<"$out")" = 10 ] && grep -qF '| `p.f111` | 12 | 0 | +12 |' <<<"$out" && ! grep -qF 'p.f101`' <<<"$out" && grep -qxF 'No function grew in summary_elems.' <<<"$out" || die "ten: $out"
n=$((n + 1))
# no per-function file in the base, a broken one, or none here: said, and no failure
rm "$d/fb/self-funcs.json"
want 0 "the base has no per-function numbers" "grew: old base" $S "$d/fc/s.json" "$d/fb/s.json"
printf '{"functions": [{"func": 1}]}' >"$d/fb/self-funcs.json"
want 0 "the base has no per-function numbers" "grew: broken base" $S "$d/fc/s.json" "$d/fb/s.json"
want 0 "the base has no per-function numbers" "grew: no base at all" $S "$d/fc/s.json"
rm "$d/fc/self-funcs.json"
want 0 "this run has no per-function numbers" "grew: no file here" $S "$d/fc/s.json" "$d/fb/s.json"

# test.sh self-check with a fake gh and git: the base run of the commit is not there, the previous successful main run is used; the mismatch of the bases is logged
mkdir -p "$d/bin"
cat >"$d/bin/gh" <<'GH'
#!/usr/bin/env bash
case "$1 $2" in
  "run list")
    case "$*" in
      *--commit*) exit 0 ;;
      *) printf '5 aaa\n4 bbb\n' ;;
    esac ;;
  "run download")
    id=$3; dir=
    while [ $# -gt 0 ]; do [ "$1" = --dir ] && dir=$2; shift; done
    [ "$id" = 4 ] || exit 1
    mkdir -p "$dir"; cp "$FAKE_BASE" "$dir/self-analysis.json" ;;
  "api repos/x/compare/"*) if [ -n "$FAKE_COMPARE" ]; then echo "$FAKE_COMPARE"; else echo 3; fi ;;
  "api repos/x/commits/"*) echo 2026-01-01T00:00:00Z ;;
esac
GH
cat >"$d/bin/git" <<'GIT'
#!/usr/bin/env bash
case "$1" in
  fetch) exit 0 ;;
  rev-parse) case "$*" in *HEAD^1*) echo parentparent ;; *) echo headsha ;; esac ;;
  *) exec /usr/bin/git "$@" ;;
esac
GIT
chmod +x "$d/bin/gh" "$d/bin/git"
out=$(env PATH="$d/bin:$PATH" GH_REPO=x BASE_SHA=eventbase FAKE_BASE="$d/base.json" RIVUS_SELF_STATS_OUT="$d/same.json" scripts/ci/test.sh self-check 2>&1) || die "test.sh self-check: $out"
case "$out" in *"base mismatch: base.sha of the event is eventbase, the first parent of the merge commit is parentparent"*) ;; *) die "no mismatch in the log: $out" ;; esac
case "$out" in *"previous successful main run 4 (bbb)"*) ;; *) die "no fallback run in the log: $out" ;; esac
case "$out" in *"| summary_elems | 102000 | 100000 |"*"the last successful main run before it, 4 (commit bbb)"*) ;; *) die "no ratio against the previous run in the report: $out" ;; esac
# the compare count reaches the note of a warning; an error body from gh is not a count and gives no note
out=$(env PATH="$d/bin:$PATH" GH_REPO=x BASE_SHA=eventbase FAKE_BASE="$d/base.json" RIVUS_SELF_STATS_OUT="$d/warn.json" scripts/ci/test.sh self-check 2>&1) || die "test.sh self-check warn: $out"
case "$out" in *"WARN"*"the 3 commits that entered main after it"*) ;; *) die "no commit count in the warning: $out" ;; esac
out=$(env PATH="$d/bin:$PATH" GH_REPO=x BASE_SHA=eventbase FAKE_BASE="$d/base.json" FAKE_COMPARE='{"message":"Not Found"}' RIVUS_SELF_STATS_OUT="$d/warn.json" scripts/ci/test.sh self-check 2>&1) || die "test.sh self-check warn: $out"
case "$out" in *WARN*) ;; *) die "no warning: $out" ;; esac
case "$out" in *"Not Found"*|*"entered main after it"*) die "an error body in the note: $out" ;; esac
n=$((n + 5))
echo "self-check_test: $n cases passed"
