#!/usr/bin/env bash
# The job bench-flow. Usage: scripts/ci/bench-flow.sh [output directory (default: bench-out)]
# It measures the flow of values and writes the result into the output directory; the workflow uploads that directory as an artifact.
# TODO(G2): the measurement. For now it does nothing.
# This is the ONE script of scripts/ci/ that may pass having run nothing (the rule of lib.sh does not apply to it until G2 puts the measurement in).
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
mkdir -p "$out"
echo "bench-flow: not implemented yet (nothing is measured)"
echo "not implemented yet" > "$out/README.txt"
