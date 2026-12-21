#!/usr/bin/env bash
# Measurement only, never merged: the self-analysis whole and narrowed to the sinks of one category.
set -euo pipefail
out="$RUNNER_TEMP/scope"
mkdir -p "$out"
go build -o "$out/rivus" ./cmd/rivus
run() { # name, category ('' = whole)
  RIVUS_SCOPE="$2" RIVUS_SCOPE_STATS="$3" python3 -I measure/timed.py "$1" \
    "$out/rivus" analyze -rules testdata/dogfood/rules.yaml -dep-depth 1 -timeout 600s ./... >"$out/$1.json" 2>"$out/$1.err"
  grep -E "^$1: wall=" "$out/$1.err" || tail -5 "$out/$1.err"
  grep '^scope' "$out/$1.err" || true
}
run whole '' 1
for c in ssrf sql_injection command_injection path_traversal '*'; do
  n=$c; [ "$c" = '*' ] && n=all
  run "$n" "$c" ''
  python3 -I measure/compare.py "$out/whole.json" "$out/$n.json" "$c"
done
