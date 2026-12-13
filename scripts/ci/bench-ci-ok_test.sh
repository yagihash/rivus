#!/usr/bin/env bash
# Checks that a pull request that runs no bench (bench_langs=[]) still passes ci-ok, and that the bench jobs are gated by bench-langs.sh alone.
# ci-ok is yagihash/actions/ci-ok (check.sh): a job that is skipped passes; a job that failed or was cancelled fails; every filter-outputs name has to be
# `true` or `false`. Usage: scripts/ci/bench-ci-ok_test.sh
source "$(dirname "$0")/lib.sh"
command -v jq >/dev/null || die "jq is needed"
wf=.github/workflows/ci.yml
bench_jobs="bench-flow bench-combos bench-flow-default bench-programs bench-axes bench-std"

# 1. the bench jobs are skipped by bench_langs / bench_combos only; the `code` filter is not a second judge
for j in $bench_jobs; do
  cond=$(awk -v j="  $j:" '$0 == j {f=1; next} f && /^  [a-z]/ {f=0} f && /^    if:/ {print; exit}' "$wf")
  case "$j" in
    bench-std) continue ;; # not in the matrix of languages
  esac
  case "$cond" in
    *outputs.code*) die "$j: the condition reads the code filter: $cond" ;;
    *outputs.bench_langs*"'[]'"* | *outputs.bench_combos*"'[]'"*) ;;
    *) die "$j: the condition does not read bench_langs/bench_combos: '$cond'" ;;
  esac
done

# 2. the needs of ci-ok, with the changes job as bench-langs.sh answers for a pull request that only touches README.md
needs_list=$(sed -n 's/^    needs: \[\(.*\)\]$/\1/p' <(awk '/^  ci-ok:/ {f=1} f' "$wf") | head -1 | tr -d ' ' | tr ',' ' ')
[ -n "$needs_list" ] || die "cannot read the needs of ci-ok"
filter_outputs=$(awk '/^  ci-ok:/ {f=1} f && /filter-outputs: \|/ {g=1; next} g && /^            / {print $1; next} g {exit}' "$wf")
[ -n "$filter_outputs" ] || die "cannot read the filter-outputs of ci-ok"
case " $filter_outputs " in *" bench_"*) die "filter-outputs of ci-ok has a bench output, which is '[]' (not true or false) when no bench runs" ;; esac
bl=$(printf 'README.md\n' | scripts/ci/bench-langs.sh)
langs=$(sed -n 's/^bench_langs=//p' <<<"$bl")
combos=$(sed -n 's/^bench_combos=//p' <<<"$bl")
[ "$langs" = '[]' ] && [ "$combos" = '[]' ] || die "README.md should run no bench: $bl"
needs='{}'
for n in $needs_list; do
  r=success
  for b in $bench_jobs; do [ "$n" = "$b" ] && r=skipped; done
  needs=$(jq -c --arg n "$n" --arg r "$r" '. + {($n): {result: $r, outputs: {}}}' <<<"$needs")
done
needs=$(jq -c --arg l "$langs" --arg c "$combos" '.changes.outputs = {bench_langs: $l, bench_combos: $c}' <<<"$needs")
for o in $filter_outputs; do needs=$(jq -c --arg o "$o" '.changes.outputs[$o] = "false"' <<<"$needs"); done

# the rules of check.sh of ci-ok
bad=$(jq -r 'to_entries[] | select(.value.result == "failure" or .value.result == "cancelled") | .key' <<<"$needs")
[ -z "$bad" ] || die "ci-ok would fail on: $bad"
[ "$(jq -r '.changes.result' <<<"$needs")" = success ] || die "the changes job is not success"
for o in $filter_outputs; do
  v=$(jq -r --arg o "$o" '.changes.outputs[$o] // ""' <<<"$needs")
  [ "$v" = true ] || [ "$v" = false ] || die "output $o is '$v'"
done
# and a bench job that failed still fails it
bad=$(jq -r '.["bench-flow"].result = "failure" | to_entries[] | select(.value.result == "failure") | .key' <<<"$needs")
[ "$bad" = bench-flow ] || die "a failed bench job was not seen"
echo "bench-ci-ok_test: ok" >&2
