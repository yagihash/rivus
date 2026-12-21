#!/usr/bin/env bash
# Checks the job `bench` of ci.yml and bench_groups of combo-dirs.sh: the groups hold each measurement of a language once, a pull request that runs the three languages has 14 bench jobs
# at most, every measurement of the job is a step of its own that runs after a failed one (`if: !cancelled()`, so that the others still run and report) and is not allowed to fail
# without failing the job (no continue-on-error), a measurement runs only after a setup that ended well, and `ci-ok` needs the job (a failed measurement fails it).
# Usage: scripts/ci/bench-job_test.sh
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/combo-dirs.sh"
wf=.github/workflows/ci.yml

# 1. every measurement of a language is in exactly one group
for l in go dart rust; do
  all=$(bench_groups "$l" | tr ' ' '\n' | sort | tr '\n' ' ')
  want=$( { echo flow small std; combo_dirs "$l"; } | tr ' ' '\n' | sed '/^$/d' | sort | tr '\n' ' ')
  [ "$all" = "$want" ] || die "bench_groups of $l holds [$all], want [$want]"
done
# 2. a pull request that runs the three languages has 14 bench jobs at most
n=$(scripts/ci/bench-langs.sh --all | sed -n 's/^bench_groups=//p' | grep -o '"lang"' | wc -l | tr -d ' ')
[ "$n" -le 14 ] || die "$n bench jobs for the three languages (14 at most)"

# 3. the steps of the job bench
job=$(awk '/^  bench:/ { j = 1; next } j && /^  [a-z-]+:/ { j = 0 } j' "$wf")
[ -n "$job" ] || die "no job bench in $wf"
# step <name>: the text of the step with that name
step() { awk -v n="      - name: $1" '$0 == n { f = 1; print; next } f && /^      - / { exit } f' <<<"$job"; }
grep -q '^        id: ready$' <<<"$(step 'Setup done')" || die "the step 'Setup done' with the id ready is missing"
for m in "Measure the flow of values:flow" "Measure the combos:combos" "Measure the small cells:small" "Measure the std functions:std"; do
  name=${m%:*} what=${m#*:}
  s=$(step "$name")
  [ -n "$s" ] || die "no step '$name'"
  grep -q '^        if: .*!cancelled()' <<<"$s" || die "'$name' does not run after a failed measurement (no !cancelled())"
  grep -q "steps.ready.outcome == 'success'" <<<"$s" || die "'$name' runs after a setup that failed"
  grep -q 'continue-on-error' <<<"$s" && die "'$name' must fail the job when it fails (continue-on-error)"
  grep -q "matrix.$what\|matrix.dirs" <<<"$s" || die "'$name' is not conditioned on its part of the matrix"
done
# the uploads keep what a failed ratchet measured, and (in a pull request only) do not fail the job
ups=$(awk '/^      - name: Keep / { n++ } END { print n + 0 }' <<<"$job")
[ "$ups" -ge 12 ] || die "only $ups upload steps in the job bench"
while IFS= read -r nm; do
  s=$(step "$nm")
  grep -q '^        if: .*!cancelled()' <<<"$s" || die "'$nm' is not kept after a failed measurement"
  case "$nm" in *scale*) ;; *) grep -q "continue-on-error: \${{ github.event_name == 'pull_request' }}" <<<"$s" || die "'$nm' has no continue-on-error for a pull request only" ;; esac
done < <(sed -n 's/^      - name: \(Keep .*\)$/\1/p' <<<"$job")

# 4. ci-ok needs the job, and a failed bench job fails it (the rules of yagihash/actions/ci-ok: failure and cancelled fail; skipped and success pass)
needs=$(sed -n 's/^    needs: \[\(.*\)\]$/\1/p' <(awk '/^  ci-ok:/ {f=1} f' "$wf") | sed -n 1p | tr -d ' ' | tr ',' ' ')
case " $needs " in *" bench "*) ;; *) die "ci-ok does not need the job bench" ;; esac
for gone in bench-flow bench-combos bench-small bench-std; do case " $needs " in *" $gone "*) die "ci-ok still needs the job $gone, which no longer exists" ;; esac; done
echo "bench-job_test: ok" >&2
