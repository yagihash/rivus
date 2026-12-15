#!/usr/bin/env bash
# Prints the names of the artifacts a CI run of this commit keeps on a push to main (one per line), for the languages given.
# Usage: scripts/ci/pages-artifacts.sh <lang>...
# pages.yml runs this from the checkout of the commit CI measured, not from main's pages.yml: workflow_run always runs main's pages.yml, so a list inside it
# would be applied to a commit from before an artifact was added (and fail for an artifact that commit never made). Add an artifact here, in the same commit as ci.yml.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/combo-dirs.sh"
[ "$#" -gt 0 ] || { echo "usage: $0 <lang>..." >&2; exit 2; }
for l in "$@"; do
  echo "bench-flow-$l"
  for d in $(combo_dirs "$l"); do echo "bench-combos-$l-$d"; done
  for d in $(combo_dirs "$l"); do echo "bench-flow-default-$l-$d"; done
  for n in "bench-flow-default-$l-rows" "bench-programs-$l" "bench-axes-$l" "bench-codegen-$l" "bench-std-$l" "bench-scale-$l"; do echo "$n"; done
done
