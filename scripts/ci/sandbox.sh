#!/usr/bin/env bash
# The job sandbox (macOS). Usage: scripts/ci/sandbox.sh
# Environment: RIVUS_SBX_RED=1 (passed by the workflow).
source "$(dirname "$0")/lib.sh"
go_test_verbose -count=1 -timeout 20m -run 'TestSandbox(Stops|Closes|Time|Output|Environment|Unavailable|Stderr|Program)' ./internal/sandbox
