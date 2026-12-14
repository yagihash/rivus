#!/usr/bin/env bash
# The scripts run under pipefail: a "| head" after a producer that writes more than the pipe holds ends the producer with SIGPIPE (141) and fails the pipe,
# so the log lines of bench-programs-measure.sh made main red at random. Runs the functions of lib.sh that those log lines call (the scripts use them, so a change
# of the script's idiom is seen here) on thousands of rows under pipefail, and checks that no script of scripts/ci and scripts/bench puts a head behind a pipe
# again (but where "|| true" wraps it). Usage: scripts/ci/pipefail-head_test.sh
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
for _ in $(seq 100); do [ "$(default_groups rust | tr '\n' ' ')" = "arg xmod async dyn " ] || die "default_groups rust lost a direction under pipefail"; done
# a source that has a head behind a pipe
bad=$(grep -nE '\| *head( |$)' scripts/ci/*.sh scripts/bench/*.sh | grep -v '_test\.sh:' | grep -v '|| true' || true)
[ -z "$bad" ] || die "a head behind a pipe (SIGPIPE under pipefail): $bad"
echo "pipefail-head_test: ok" >&2
