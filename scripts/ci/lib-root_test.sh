#!/usr/bin/env bash
# lib.sh finds the root of the repository from its own path. When it is read by a relative path ("scripts/ci/x.sh") and CDPATH is exported, a bare `cd` prints
# its target and may take a directory of CDPATH that has the same relative path, so ROOT came out as two lines or as another directory. Usage: scripts/ci/lib-root_test.sh
set -euo pipefail
repo=$(CDPATH= cd -- "$(dirname "$0")/../.." >/dev/null && pwd)
t=$(mktemp -d "${TMPDIR:-/tmp}/lib-root-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
# a directory of CDPATH that has the same relative path as the repository's scripts/ci
mkdir -p "$t/cdp/scripts/ci"
out=$(cd "$repo" && CDPATH="$t/cdp" bash -c 'export CDPATH; source scripts/ci/lib.sh; printf "%s\n" "$ROOT"')
[ "$out" = "$repo" ] || { echo "error: ROOT is not the root of the repository: [$out] (want [$repo])" >&2; exit 1; }
echo "ok: ROOT is one line, the root of the repository, with CDPATH exported"
