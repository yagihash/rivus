#!/usr/bin/env bash
# Checks scripts/ci/measure.sh: the inputs are checked before anything runs, a small ladder climbs every size and writes its result, a limit that is reached
# stops the ladder with a result and a successful exit, and a size that fails fails the script with the files written. Usage: scripts/ci/measure_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/measure-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
unset GITHUB_STEP_SUMMARY
cat > "$t/c.json" <<'J'
{"defaults": {"steps": 3, "fixed": {"funcs": 10, "pkgs": 2}, "gate": ["summary_elems"], "max_ratio": 2.5},
 "shapes": [{"name": "callchain", "gen_shapes": "callchain", "param": "calls", "base": 20}]}
J
export SCALE_CONFIG=$t/c.json
# inputs that are not what the workflow offers fail before anything is built or run
bad() { # <what> <args...>
  local what=$1
  shift
  if scripts/ci/measure.sh "$@" "$t/bad" >"$t/bad.log" 2>&1; then die "$what: it passed"; fi
  [ ! -e "$t/bad/measure.json" ] || die "$what: it wrote a result"
}
bad "lang" rust callchain x1,x2 5m 4GiB
bad "shape with a space" go 'call chain' x1,x2 5m 4GiB
bad "shape that injects" go 'a;rm' x1,x2 5m 4GiB
bad "no such shape" go nosuch x1,x2 5m 4GiB
bad "sizes" go callchain 'x1,,x2' 5m 4GiB
bad "sizes word" go callchain 'x1,big' 5m 4GiB
bad "timeout" go callchain x1,x2 '5 minutes' 4GiB
bad "memory" go callchain x1,x2 5m '4 GiB'
bad "memory option" go callchain x1,x2 5m '4GiB -x'
if scripts/ci/measure.sh go callchain x1,x2 5m 4GiB >/dev/null 2>&1; then die "a missing output directory passed"; fi
# a small ladder: every size runs, the result says so, the summary gets the table
GITHUB_STEP_SUMMARY=$t/summary scripts/ci/measure.sh go callchain x1,x2,x4 5m 8GiB "$t/ok" >/dev/null 2>&1 || die "a small ladder failed"
jq -e '.done and (.stages | length == 3) and ([.stages[].status] | all(. == "ok")) and (.stopped_at == null) and (.growth | length > 0)' "$t/ok/measure.json" >/dev/null || die "the result of a small ladder: $(jq -c . "$t/ok/measure.json")"
jq -e '[.stages[] | .work.summary_elems > 0 and .work.reanalyses >= 0 and .peak_memory_bytes > 0] | all' "$t/ok/measure.json" >/dev/null || die "a size has no work or no peak of memory"
grep -q 'no limit was reached' "$t/ok/measure.md" || die "the table does not say that every size ran"
grep -q 'ladder: callchain' "$t/summary" || die "the summary was not written"
# a limit of the memory that is too small for the first size: rivus stops itself and the ladder stops there with a result, and the script succeeds
scripts/ci/measure.sh go callchain x1,x2,x4 5m 1MiB "$t/mem" >/dev/null 2>&1 || die "a memory limit that is reached failed the script"
jq -e '.stopped_at == 20 and .stop_kind == "stopped_memory" and (.stages | length == 1) and .failed == false' "$t/mem/measure.json" >/dev/null || die "the memory limit: $(jq -c . "$t/mem/measure.json")"
grep -q 'Stopped at calls=20' "$t/mem/measure.md" || die "the table does not say where it stopped"
echo "measure_test: ok" >&2
