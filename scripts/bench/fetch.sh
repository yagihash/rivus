#!/usr/bin/env bash
# Prints the path of a checkout of rivus-bench at the commit of scripts/bench/rivus-bench.version (fetched into $BENCH_CACHE/rivus-bench, and its
# commit checked after the fetch; BENCH_CACHE is outside the work tree, by default under RUNNER_TEMP or TMPDIR). Usage: scripts/bench/fetch.sh
# RIVUS_BENCH=<a checkout> uses that checkout as it is (for a machine that cannot reach GitHub); its commit is not forced, flow.sh writes the one it is at.
set -euo pipefail
ROOT=$(CDPATH= cd -- "$(dirname "${BASH_SOURCE[0]}")/../.." >/dev/null && pwd)

if [ -n "${RIVUS_BENCH:-}" ]; then
  [ -d "$RIVUS_BENCH" ] || { echo "error: RIVUS_BENCH=$RIVUS_BENCH is not a directory" >&2; exit 1; }
  (CDPATH= cd -- "$RIVUS_BENCH" >/dev/null && pwd)
  exit 0
fi

want=$(grep -E '^[0-9a-f]{40}$' "$ROOT/scripts/bench/rivus-bench.version" || true)
[ "$(printf '%s\n' "$want" | grep -c .)" = 1 ] || { echo "error: scripts/bench/rivus-bench.version must hold exactly one 40-digit commit" >&2; exit 1; }
dir=${BENCH_CACHE:-${RUNNER_TEMP:-${TMPDIR:-/tmp}}/rivus-bench-cache}/rivus-bench
# $dir/.git is checked first: in a directory that is not a repository, git would look at the repository around it (BENCH_CACHE inside a work tree).
if [ ! -e "$dir/.git" ] || [ "$(git -C "$dir" rev-parse HEAD 2>/dev/null || true)" != "$want" ]; then
  rm -rf "$dir"
  mkdir -p "$dir"
  git -C "$dir" init -q
  git -C "$dir" fetch -q --depth=1 https://github.com/yagihash/rivus-bench "$want" >&2
  git -C "$dir" checkout -q --detach FETCH_HEAD >&2
fi
got=$(git -C "$dir" rev-parse HEAD)
[ "$got" = "$want" ] || { echo "error: rivus-bench is at $got, not at $want" >&2; exit 1; }
echo "$dir"
