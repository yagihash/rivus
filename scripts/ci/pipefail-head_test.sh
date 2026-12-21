#!/usr/bin/env bash
# The scripts run under pipefail: a "| head" after a producer that writes more than the pipe holds ends the producer with SIGPIPE (141) and fails the pipe,
# so the log lines of bench-programs-measure.sh made main red at random. Runs the functions of lib.sh that those log lines call (the scripts use them, so a change
# of the script's idiom is seen here) on thousands of rows under pipefail, and checks that no script of scripts/ci and scripts/bench puts a head behind a pipe
# again (but where "|| true" wraps it), nor a grep that closes the pipe at its first match (-q, --quiet, --silent, -m), which breaks the producer the same way (a comment is not
# checked). Usage: scripts/ci/pipefail-head_test.sh
source "$(dirname "$0")/lib.sh"
set -o pipefail
t=$(mktemp -d "$TMP_DIR/pipefail-head-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
awk 'BEGIN { for (i = 1; i <= 20000; i++) printf "g\t%d\t3\t4\t5\textra\t7\t8\t9\t10\ttrue\t12\tsilent_miss\t14\t15\t16\t17\n", i }' >"$t/rows.tsv"
# the way the script uses them: in a group whose output goes on, under pipefail
out=$({ first_calls_rows extra "$t/rows.tsv"; echo "rc=$?"; })
[ "$(printf '%s\n' "$out" | wc -l | tr -d ' ')" = 61 ] || die "the first 60 rows were not given: $out"
[ "$(printf '%s\n' "$out" | tail -1)" = "rc=0" ] || die "first_calls_rows did not end with 0"
out=$(first_missed_flow_rows "$t/rows.tsv")
[ "$(printf '%s\n' "$out" | wc -l | tr -d ' ')" = 80 ] || die "the first 80 rows were not given"
[ "$(printf '%s\n' "$out" | sed -n 1p)" = "$(printf 'g\t4\t9\t10\tsilent_miss\t17')" ] || die "the columns changed"
# default_groups of combo-dirs.sh used to pipe combo_dirs into `grep -q`, which closed the pipe early: the echo failed with a broken pipe and a direction went missing
source "$(dirname "$0")/combo-dirs.sh"
for _ in $(seq 100); do [ "$(default_groups other | tr '\n' ' ')" = "arg xmod " ] || die "default_groups lost a direction under pipefail"; done
# pipe_closers <files>: the lines where a reader closes the pipe before its producer ends: "| head" and a grep that stops at its first match or says nothing (-q among other flags, -E -q,
# --quiet, --silent, -m N, --max-count), except "|| true" lines, comment lines and this test itself (its shapes). A trailing comment (whitespace, then #) is cut off before the match; a "#" glued to a word
# ("$#", "${#x}") is not taken for one, and a " #" inside a quoted string is, so a closer after it is not seen (a limit of the check). egrep and fgrep count as grep. The word after -e, -f,
# --regexp or --file is a pattern or a file, not an option ("grep -e -q x" reads no -q), so it is cut off before the match (only when the flag word has no q or m, which would close the pipe itself).
pipe_closers() {
  grep -n '' /dev/null "$@" | grep -v 'pipefail-head_test\.sh:' | grep -vE '^[^:]+:[0-9]+:[[:space:]]*#' | sed -E 's/[[:space:]]+#.*$//' |
    sed -E 's/ +(-[a-ln-pr-zA-Z]*[ef]|--regexp|--file)[ =]+[^ |]+//g' |
    grep -E '\| *(head( |$)|[ef]?grep( +-[^ ]+)* +(-[a-zA-Z]*[qm][a-zA-Z0-9]*|--quiet|--silent|--max-count[= ]?[0-9]*)( |$))' | grep -v '|| true' || true
}
# the check itself: it must fail on the shapes that broke, and not on the safe ones
printf '%s\n' 'a | head -1' 'a | grep -q x' 'a | grep -iq x' 'a | grep -qx x' 'a | grep -E -q x' 'a | grep --quiet x' 'a | grep --silent x' 'a | grep -m1 x' 'a | grep -m 1 x' 'a | grep --max-count=1 x' \
  'a | grep -q x || true' '# a | grep -q x' 'a | grep -c x' 'a | grep -E x' 'a # | grep -q x' \
  'a | egrep -q x' 'a | fgrep -q x' 'a | egrep -m1 x' 'a | fgrep --quiet x' 'a | grep -e -q x' 'a | grep --regexp -q x' 'a | grep -E -e -m x' 'a | egrep -c x' 'a | tail -f | grep -q x' 'a | grep -e x|head -1' >"$t/shapes.sh"
[ "$(pipe_closers "$t/shapes.sh" | wc -l | tr -d ' ')" = 16 ] || die "the check does not tell the closing shapes apart: $(pipe_closers "$t/shapes.sh")"
bad=$(pipe_closers scripts/ci/*.sh scripts/bench/*.sh scripts/*_test.sh scripts/scalecmp/*_test.sh)
[ -z "$bad" ] || die "a reader that closes the pipe early (head, grep -q; SIGPIPE under pipefail): $bad"
echo "pipefail-head_test: ok" >&2
