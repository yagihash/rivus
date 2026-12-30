#!/usr/bin/env bash
# Runs a step of the jobs bench and bench-flow-default. Usage: scripts/ci/bench-step.sh <script> [arguments...]
# The status is the script's. When it fails, the last lines of the log say why: the counts that differ from a baseline, of this step and of the failed steps before it,
# and what to do (see bench_note in lib.sh).
source "$(dirname "$0")/lib.sh"
[ $# -gt 0 ] || die "usage: scripts/ci/bench-step.sh <script> [arguments...]"
status=0
bench_run "$(basename "$1" .sh)" "$@" || status=$?
[ "$status" -eq 0 ] || bench_reasons >&2
exit "$status"
