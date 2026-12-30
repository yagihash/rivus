#!/usr/bin/env bash
# The last step of the jobs bench and bench-flow-default. Usage: scripts/ci/bench-reasons.sh
# It says again why the job failed, at the end of its log and at the top of its summary ($GITHUB_STEP_SUMMARY), then adds what the steps kept for the summary
# (bench_summary_add of lib.sh). It judges nothing: it succeeds whether or not a step failed. What it showed is removed, so running it again adds nothing.
source "$(dirname "$0")/lib.sh"
later=$TMP_DIR/bench-summary-later
why=$(bench_reasons)
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  if [ -n "$why" ]; then printf '## Why the bench failed\n\n```\n%s\n```\n' "$why" >>"$GITHUB_STEP_SUMMARY"; fi
  if [ -s "$later" ]; then cat "$later" >>"$GITHUB_STEP_SUMMARY"; fi
fi
if [ -n "$why" ]; then printf '%s\n' "$why" >&2; fi
rm -f "$later" "$(bench_reasons_file)"
