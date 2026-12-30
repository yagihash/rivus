#!/usr/bin/env bash
# Tests scripts/ci/self-check.sh: the judgement of the self-analysis against the base (warn, fail, per function, approval, limit, no base). Usage: scripts/ci/self-check_test.sh
source "$(dirname "$0")/lib.sh"
d=$(mktemp -d "$TMP_DIR/self-check-test.XXXXXX")
trap 'rm -rf "$d"' EXIT
mk() { printf '{"summary_elems": %s, "summary_sink_reaches": 2000, "functions": %s, "passes": 5, "seconds": 80, "adds_total": 1000000}\n' "$2" "$3" >"$d/$1.json"; }
mkdir "$d/approved"
echo '{"pr": 7, "max_elems": 150000, "reason": "x"}' >"$d/approved/7.json"
echo '{"pr": 7, "max_elems": 150000, "reason": "x"}' >"$d/approved/9.json"
n=0
# want <exit status> <text in the output or ''> <label> <env...> -- <args...>
want() {
  local code=$1 text=$2 label=$3 out rc=0
  shift 3
  out=$(env SELF_APPROVED_DIR="$d/approved" "$@" 2>&1) || rc=$?
  [ "$rc" -eq "$code" ] || die "$label: exit $rc, want $code: $out"
  case "$out" in *"$text"*) ;; *) die "$label: no '$text' in: $out" ;; esac
  n=$((n + 1))
}
S=scripts/ci/self-check.sh
mk base 100000 4000
mk same 102000 4000
out=$($S "$d/same.json" "$d/base.json"); case "$out" in *WARN*) die "2% warned" ;; esac; n=$((n + 1))
mk warn 108000 4000;   want 0 "WARN" "+8% warns" $S "$d/warn.json" "$d/base.json"
mk big 120000 4000;    want 1 "FAIL" "+20% fails" PR_NUMBER=1 $S "$d/big.json" "$d/base.json"
mk code 120000 4800;   want 0 "per function did not" "+20% with the same per function passes" $S "$d/code.json" "$d/base.json"
mk appr 120000 4000;   want 0 "approves it" "approved pr passes" PR_NUMBER=7 $S "$d/appr.json" "$d/base.json"
want 1 "FAIL" "an approval of another pr does not count" PR_NUMBER=8 $S "$d/appr.json" "$d/base.json"
want 1 "is invalid" "a file whose pr differs from its name is invalid" PR_NUMBER=9 $S "$d/appr.json" "$d/base.json"
want 1 "FAIL" "no directory means no approval" PR_NUMBER=7 SELF_APPROVED_DIR="$d/none" $S "$d/appr.json" "$d/base.json"
mk over 204000 4000;   want 1 "is over the limit" "over 50 per function fails without a base" $S "$d/over.json"
mk edge 200000 4000;   want 0 "no base" "exactly 50 per function passes" $S "$d/edge.json"
mk tiny 200010 4000;   want 1 "is over the limit" "50.0025 per function fails (the raw value is judged, not the rounded one)" $S "$d/tiny.json"
mk huge 300000 6000;   want 0 "no base" "a large total passes while per function is under 50" $S "$d/huge.json"
printf '{"summary_elems": 1000, "summary_sink_reaches": 2000, "seconds": 1}\n' >"$d/nofn.json"; want 1 "functions is missing" "no functions fails" $S "$d/nofn.json"
mk zero 1000 0;        want 1 "functions is missing" "zero functions fails" $S "$d/zero.json"
mk fine 150000 4000;   want 0 "no base" "no base: only the limit" $S "$d/fine.json" "$d/missing.json"
want 1 "is over the limit" "the limit is not approvable" PR_NUMBER=7 SELF_MAX_PER_FUNC=20 $S "$d/appr.json" "$d/base.json"
# no base: the first line of the report is the notice, and it does not fail
out=$($S "$d/fine.json" "$d/missing.json"); [ "$(head -1 <<<"$out")" = "> **⚠ no base: the ratios (summary_elems and summary_sink_reaches +5% / +15%, adds_total +5% / +10%) were not judged. Only the limits were.**" ] || die "no base: not on top: $out"; n=$((n + 1))
# the report, with the ratio, is kept beside the stats (the artifact holds it for from-ci.sh)
$S "$d/warn.json" "$d/base.json" >/dev/null; grep -qF '| summary_elems | 108000 | 100000 | 8.0% |' "$d/self-check.md" || die "the report is not beside the stats"; n=$((n + 1))
# the note of a base taken from an earlier run is in the report
want 0 "run 9 (commit abc)" "the note of the base" SELF_BASE_NOTE="run 9 (commit abc)" $S "$d/same.json" "$d/base.json"

# the base of an earlier run: the warning and the failure say how many commits are in between
want 0 "the 3 commits that entered main after it" "warn names the commits since the base" SELF_BASE_SHA=bbb SELF_BASE_AHEAD=3 $S "$d/warn.json" "$d/base.json"
want 1 "the 3 commits that entered main after it" "fail names the commits since the base" PR_NUMBER=1 SELF_BASE_SHA=bbb SELF_BASE_AHEAD=3 $S "$d/big.json" "$d/base.json"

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
out=$($S "$d/after.json" "$d/before.json" 2>&1) && die "+19% more work passed: $out"
for row in '| adds_total | 10836619 | 9101593 | 19.1% |' '| reanalyses | 19000 | 20000 | -5.0% |' '| cell_paths_total | 1000000 | 500000 | 100.0% |'; do
  grep -qxF "$row" "$d/self-check.md" || die "work: no row '$row' in: $out"
done
case "$out" in *"FAIL: adds_total grew by 19.06%"*) ;; *) die "work: not judged: $out" ;; esac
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

# adds_total: the limit that does not move, with a base and without one, and the growth against the base
adds() { printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000, "adds_total": %s}\n' "$2" >"$d/$1.json"; }
adds atlimit 14000000; adds overlimit 14000001; adds atnear 13300000; adds overnear 13300001
want 0 "WARN: adds_total 14000000 is over 95%" "exactly the limit passes" $S "$d/atlimit.json"
want 1 "base none, now 14000001, limit 14000000" "one over the limit fails without a base" $S "$d/overlimit.json"
want 1 "base 14000000, now 14000001, limit 14000000" "one over the limit fails with a base, and says the three numbers" $S "$d/overlimit.json" "$d/atlimit.json"
want 1 "analysed one more round" "the failure names the common cause" $S "$d/overlimit.json"
out=$($S "$d/atnear.json"); case "$out" in *WARN*) die "exactly 95% warned: $out" ;; esac; n=$((n + 1))
want 0 "is over 95% of the limit" "one over 95% warns" $S "$d/overnear.json"
want 0 "its growth (+5% / +10%) was not judged" "no base: the growth is said to be not judged" $S "$d/atnear.json"
printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000}\n' >"$d/noadds.json"
want 0 "The base has no adds_total" "a base without adds_total" $S "$d/atnear.json" "$d/noadds.json"
want 1 "adds_total is missing" "stats without adds_total fail" $S "$d/noadds.json"
adds a100 10000000; adds a105 10500000; adds a105x 10500001; adds a110 11000000; adds a110x 11000001
out=$($S "$d/a105.json" "$d/a100.json"); case "$out" in *WARN*|*FAIL*) die "exactly +5% judged: $out" ;; esac; n=$((n + 1))
want 0 "WARN: adds_total grew by 5.00%" "just over +5% warns" $S "$d/a105x.json" "$d/a100.json"
want 0 "WARN: adds_total grew by 10.00%" "exactly +10% only warns" $S "$d/a110.json" "$d/a100.json"
want 1 "base 10000000, now 11000001, limit 11000000" "just over +10% fails" PR_NUMBER=1 $S "$d/a110x.json" "$d/a100.json"
want 1 "the 3 commits that entered main after it" "the growth names the commits since the base" SELF_BASE_SHA=bbb SELF_BASE_AHEAD=3 $S "$d/a110x.json" "$d/a100.json"
approve() { echo "$2" >"$d/approved/$1.json"; }
approve 20 '{"pr": 20, "max_adds": 11000001, "reason": "x"}'
approve 21 '{"pr": 21, "max_adds": 11000000, "reason": "x"}'
approve 22 '{"pr": 22, "max_elems": 99999999, "reason": "x"}'
approve 23 '{"pr": 23, "max_adds": "1", "reason": "x"}'
approve 24 '{"pr": 24, "max_elems": "1", "reason": "x"}'
approve 25 '{"pr": 25, "max_adds": 99999999, "reason": "x"} {"pr": 25}'
approve 26 ''
approve 27 '{"pr": 27, "max_adds": 99999999, "reason": "x"}'
want 0 "approves it" "a max_adds that covers it" PR_NUMBER=20 $S "$d/a110x.json" "$d/a100.json"
want 1 "FAIL: adds_total grew" "a max_adds under it" PR_NUMBER=21 $S "$d/a110x.json" "$d/a100.json"
want 1 "FAIL: adds_total grew" "a file without max_adds does not approve adds_total" PR_NUMBER=22 $S "$d/a110x.json" "$d/a100.json"
for pr in 23 24 25 26; do
  want 1 "is invalid" "approval file $pr is invalid" PR_NUMBER=$pr $S "$d/a110x.json" "$d/a100.json"
done
want 1 "is invalid" "a quoted max_elems does not approve summary_elems" PR_NUMBER=24 $S "$d/appr.json" "$d/base.json"
want 1 "No approval file raises it" "an approval does not raise the limit" PR_NUMBER=27 $S "$d/overlimit.json" "$d/atlimit.json"
# three pull requests of +9% each: every one passes against its base, and the third is stopped by the limit
adds g0 11000000; adds g1 11990000; adds g2 13069100; adds g3 14245319
want 0 "WARN" "first +9%" $S "$d/g1.json" "$d/g0.json"
want 0 "WARN" "second +9%" $S "$d/g2.json" "$d/g1.json"
want 1 "over the limit: base 13069100, now 14245319, limit 14000000" "third +9%" $S "$d/g3.json" "$d/g2.json"

# summary_sink_reaches: judged as summary_elems is, on its own (summary_elems does not move here), with its own approval key
reach() { printf '{"summary_elems": 100000, "summary_sink_reaches": %s, "functions": %s, "adds_total": 1000000}\n' "$2" "$3" >"$d/$1.json"; }
reach r100 2000 4000; reach r105 2100 4000; reach r108 2160 4000; reach r120 2400 4000; reach rcode 2400 4800
out=$($S "$d/r105.json" "$d/r100.json"); case "$out" in *WARN*|*FAIL*) die "exactly +5% sink reaches judged: $out" ;; esac; n=$((n + 1))
want 0 "WARN: summary_sink_reaches grew by 8.0%" "+8% sink reaches warns" $S "$d/r108.json" "$d/r100.json"
want 1 "FAIL: summary_sink_reaches grew by 20.0%" "+20% sink reaches fails" PR_NUMBER=1 $S "$d/r120.json" "$d/r100.json"
want 0 "summary_sink_reaches grew by 20.0% but per function did not" "+20% with the same per function passes" $S "$d/rcode.json" "$d/r100.json"
grep -qxF '| summary_sink_reaches | 2400 | 2000 | 20.0% |' "$d/self-check.md" && grep -qxF '| sink reaches per function | 0.50 | 0.50 | 0.0% |' "$d/self-check.md" || die "sink reaches: no rows: $(cat "$d/self-check.md")"; n=$((n + 1))
echo '{"pr": 30, "max_sink_reaches": 2400, "reason": "x"}' >"$d/approved/30.json"
echo '{"pr": 31, "max_elems": 99999999, "max_sink_reaches": 2399, "reason": "x"}' >"$d/approved/31.json"
echo '{"pr": 32, "max_sink_reaches": "1", "reason": "x"}' >"$d/approved/32.json"
want 0 "approves it" "a max_sink_reaches that covers it" PR_NUMBER=30 $S "$d/r120.json" "$d/r100.json"
want 1 "FAIL: summary_sink_reaches grew" "max_elems does not approve sink reaches" PR_NUMBER=31 $S "$d/r120.json" "$d/r100.json"
want 1 "is invalid" "a quoted max_sink_reaches is invalid" PR_NUMBER=32 $S "$d/r120.json" "$d/r100.json"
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
out=$(env PATH="$d/bin:$PATH" GH_REPO=x BASE_SHA=eventbase FAKE_BASE="$d/base.json" RIVUS_SELF_STATS_OUT="$d/same.json" SELF_APPROVED_DIR="$d/approved" scripts/ci/test.sh self-check 2>&1) || die "test.sh self-check: $out"
case "$out" in *"base mismatch: base.sha of the event is eventbase, the first parent of the merge commit is parentparent"*) ;; *) die "no mismatch in the log: $out" ;; esac
case "$out" in *"previous successful main run 4 (bbb)"*) ;; *) die "no fallback run in the log: $out" ;; esac
case "$out" in *"| summary_elems | 102000 | 100000 |"*"the last successful main run before it, 4 (commit bbb)"*) ;; *) die "no ratio against the previous run in the report: $out" ;; esac
# the compare count reaches the note of a warning; an error body from gh is not a count and gives no note
out=$(env PATH="$d/bin:$PATH" GH_REPO=x BASE_SHA=eventbase FAKE_BASE="$d/base.json" RIVUS_SELF_STATS_OUT="$d/warn.json" SELF_APPROVED_DIR="$d/approved" scripts/ci/test.sh self-check 2>&1) || die "test.sh self-check warn: $out"
case "$out" in *"WARN"*"the 3 commits that entered main after it"*) ;; *) die "no commit count in the warning: $out" ;; esac
out=$(env PATH="$d/bin:$PATH" GH_REPO=x BASE_SHA=eventbase FAKE_BASE="$d/base.json" FAKE_COMPARE='{"message":"Not Found"}' RIVUS_SELF_STATS_OUT="$d/warn.json" SELF_APPROVED_DIR="$d/approved" scripts/ci/test.sh self-check 2>&1) || die "test.sh self-check warn: $out"
case "$out" in *WARN*) ;; *) die "no warning: $out" ;; esac
case "$out" in *"Not Found"*|*"entered main after it"*) die "an error body in the note: $out" ;; esac
n=$((n + 5))
echo "self-check_test: $n cases passed"
