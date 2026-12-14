#!/usr/bin/env bash
# The scripts run under pipefail: a "| head" after a producer that writes more than the pipe holds ends the producer with SIGPIPE (141) and fails the pipe,
# so the log lines of bench-programs-measure.sh made main red at random. Checks that the first-N idioms used instead give 0 for thousands of lines, and that
# no script of scripts/ci and scripts/bench puts a head behind a pipe again (but where "|| true" wraps it). Usage: scripts/ci/pipefail-head_test.sh
source "$(dirname "$0")/lib.sh"
set -o pipefail
big() { awk 'BEGIN { for (i = 1; i <= 20000; i++) printf "g\t%d\t3\t4\t5\textra\t7\t8\t9\t10\ttrue\t12\tsilent_miss\t14\t15\t16\t17\n", i }'; }
t=$(mktemp -d "$TMP_DIR/pipefail-head-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
big >"$t/rows.tsv"
# the two commands of bench-programs-measure.sh's log
out=$(awk -F'\t' -v c=extra '$6 == c && n++ < 60' "$t/rows.tsv"; echo "rc=$?")
[ "$(printf '%s\n' "$out" | wc -l | tr -d ' ')" = 61 ] || die "the first 60 rows were not given"
out=$(awk -F'\t' -v OFS='\t' '$11 == "true" && ($13 == "silent_miss" || $13 == "uncertain_miss") && n++ < 80 { print $1, $4, $9, $10, $13, $17 }' "$t/rows.tsv")
[ "$(printf '%s\n' "$out" | wc -l | tr -d ' ')" = 80 ] || die "the first 80 rows were not given"
[ "$(printf '%s\n' "$out" | head -1)" = "$(printf 'g\t4\t9\t10\tsilent_miss\t17')" ] || die "the columns changed"
# find -quit and sed q behind a large producer
find "$t" -type f -size +0 -print -quit | grep -q . || die "find -quit found nothing"
sed -n '/^g/{s///p;q;}' "$t/rows.tsv" >/dev/null || die "sed q failed under pipefail"
# a source that has a head behind a pipe
bad=$(grep -nE '\| *head( |$)' scripts/ci/*.sh scripts/bench/*.sh | grep -v '_test\.sh:' | grep -v '|| true' || true)
[ -z "$bad" ] || die "a head behind a pipe (SIGPIPE under pipefail): $bad"
