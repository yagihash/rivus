#!/usr/bin/env bash
# Decides how the check of the baseline against the base's (`benchcmp ratchet -base`) is judged. Usage: scripts/ci/bench-base-mode.sh < changed-files
# It reads the files a pull request changed (one path per line) and prints `warn` when the change only changes the definition or the ground truth of the
# bench (scripts/benchcmp/** or scripts/bench/rivus-bench.version) and no code of the analysis (cmd/**, internal/**, extractor/**); otherwise `fail`.
# No file at all is `fail` too (nothing is known). Why: README.md of scripts/benchcmp.
set -euo pipefail
def=0 code=0 n=0
while IFS= read -r f; do
  [ -n "$f" ] || continue
  n=$((n + 1))
  case "$f" in
    scripts/benchcmp/* | scripts/bench/rivus-bench.version) def=1 ;;
    cmd/* | internal/* | extractor/*) code=1 ;;
  esac
done
if [ "$n" -gt 0 ] && [ "$def" -eq 1 ] && [ "$code" -eq 0 ]; then echo warn; else echo fail; fi
