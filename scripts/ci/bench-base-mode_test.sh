#!/usr/bin/env bash
# Checks scripts/ci/bench-base-mode.sh: warn only for a change of benchcmp or of the version without a change of the analysis; fail otherwise.
# Usage: scripts/ci/bench-base-mode_test.sh
source "$(dirname "$0")/lib.sh"
mode() { printf '%s' "$1" | scripts/ci/bench-base-mode.sh; }
check() { [ "$(mode "$2")" = "$1" ] || die "bench-base-mode: want $1 for: $2"; }
check warn $'scripts/benchcmp/compare.go\nscripts/bench/baseline.json\n'
check warn $'scripts/bench/rivus-bench.version\nscripts/bench/baseline.json\n'
check warn $'scripts/benchcmp/README.md\nscripts/bench/rivus-bench.version\n'
check fail $'scripts/benchcmp/compare.go\ninternal/flow/x.go\n'
check fail $'scripts/bench/rivus-bench.version\ncmd/rivus/main.go\n'
check fail $'scripts/benchcmp/a.go\ngo.mod\n'
check fail $'scripts/benchcmp/a.go\ngo.sum\n'
check fail $'scripts/benchcmp/a.go\nMakefile\n'
check fail $'scripts/benchcmp/a.go\nscripts/ci/bench-flow.sh\n'
check fail $'scripts/benchcmp/a.go\nextractor/dart/x.dart\n'
check fail $'scripts/bench/baseline.json\n'
check fail $'README.md\n'
check fail ''
echo "bench-base-mode_test: ok" >&2
