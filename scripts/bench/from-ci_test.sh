#!/usr/bin/env bash
# Checks that scripts/bench/from-ci.sh fails in plain words, and writes nothing, for a run whose artifacts are not all there (a pull request's CI does not fail a job
# for a failed upload, so such a run exists). Usage: scripts/bench/from-ci_test.sh
source "$(dirname "$0")/../ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/from-ci-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mkdir -p "$t/a/bench-flow-go" "$t/a/bench-flow-default-go-rows" "$t/a/bench-combos-go-arg" "$t/b"
# the programs' precision and recall are the first thing from-ci.sh reads, so every fake run holds them
mkdir -p "$t/a/bench-programs-go" "$t/c/bench-programs-go"
printf '### Metrics\n\n| language | group | precision | recall |\n| --- | --- | ---: | ---: |\n| go | total | 1/1 (100.0%%) | 1/1 (100.0%%) |\n' | tee "$t/a/bench-programs-go/summary.md" >"$t/c/bench-programs-go/summary.md"
# a run without combos and default flags (a pull request that changes neither) writes the block, and still fails for an artifact it should hold
mkdir -p "$t/c/bench-flow-go" "$t/base/flow"
echo '{}' >"$t/base/flow/go.json"
if FROM_CI_BASELINES="$t/base" scripts/bench/from-ci.sh -d "$t/c" go >"$t/out" 2>&1; then die "from-ci.sh passed for a run with missing artifacts"; fi
grep -q '## CI measurements' "$t/out" || die "no block: $(cat "$t/out")"
grep -q 'did not measure the combos' "$t/out" || die "no word on the combos: $(cat "$t/out")"
# the run kept a language's first artifact only: the others are missing
if FROM_CI_BASELINES="$t/base" scripts/bench/from-ci.sh -d "$t/a" go >"$t/out" 2>&1; then die "from-ci.sh passed for a run with missing artifacts"; fi
grep -q 'is not in' "$t/out" || die "the failure does not name the missing artifact: $(cat "$t/out")"
grep -q 'upload' "$t/out" || die "the failure does not say the upload may have failed: $(cat "$t/out")"
[ "$(cat "$t/base/flow/go.json")" = '{}' ] || die "the baselines were written"
# a directory without any bench-flow artifact
if scripts/bench/from-ci.sh -d "$t/b" >"$t/out" 2>&1; then die "from-ci.sh passed for a run with no artifact"; fi
grep -q 'no bench-flow-<lang> artifact' "$t/out" || die "the failure for no artifact is unclear: $(cat "$t/out")"
# the rows of the work of the whole run reach the block as self-check.sh wrote them, with a base that has the values and one that does not
mkdir -p "$t/s/self-analysis"
printf '{"summary_elems": 100000, "summary_sink_reaches": 2000, "functions": 4000, "adds_total": 1100, "reanalyses": 40, "cell_paths_total": 600}\n' >"$t/s/self-analysis/self-analysis.json"
printf '{"summary_elems": 100000, "functions": 4000, "adds_total": 1000, "reanalyses": 50, "cell_paths_total": 500}\n' >"$t/self-base.json"
printf '{"summary_elems": 100000, "functions": 4000}\n' >"$t/self-old.json"
block() { # block <base stats>: from-ci.sh's block after self-check.sh judged against it
  env -u GITHUB_STEP_SUMMARY scripts/ci/self-check.sh "$t/s/self-analysis/self-analysis.json" "$1" >/dev/null
  scripts/bench/from-ci.sh -d "$t/s" >"$t/out" 2>"$t/err" || die "from-ci.sh failed for a run with only the self-analysis: $(cat "$t/err")"
}
block "$t/self-base.json"
for row in '| adds_total | 1100 | 1000 | 10.0% |' '| reanalyses | 40 | 50 | -20.0% |' '| cell_paths_total | 600 | 500 | 20.0% |'; do
  grep -qxF "$row" "$t/out" || die "no row '$row' in the block: $(cat "$t/out")"
done
block "$t/self-old.json"
for row in '| adds_total | 1100 | - | - |' '| reanalyses | 40 | - | - |' '| cell_paths_total | 600 | - | - |'; do
  grep -qxF "$row" "$t/out" || die "old base: no row '$row' in the block: $(cat "$t/out")"
done

echo "from-ci_test: ok" >&2
