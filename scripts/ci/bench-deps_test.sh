#!/usr/bin/env bash
# Checks scripts/ci/bench-deps.sh with a stub of rivus and of `go mod download`: a count of validator above the record fails (gin's is only recorded), one at it or below it passes, exit 4 is read, any other exit fails,
# and the same run twice gives the same summary. Usage: scripts/ci/bench-deps_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-deps-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
printf '#!/usr/bin/env bash\nexit 0\n' >"$t/bin/go"
# the stub prints the stats that $STUB_<PROGRAM> names ("exit budget timeouts"), the program being the directory it runs in
cat >"$t/rivus" <<'STUB'
#!/usr/bin/env bash
p=$(basename "$PWD"); echo "$p $*" >>"${STUB_ARGS:-/dev/null}"; v=STUB_$(echo "$p" | tr a-z A-Z); read -r rc b f <<<"${!v:-0 0 0}"
printf '{"stats":{"budget_exhausted":%s,"func_timeouts":%s,"adds_max_single_run":7,"adds_total":9,"functions":3,"duration_ms":5}}' "$b" "$f"
exit "$rc"
STUB
chmod +x "$t/bin/go" "$t/rivus"
cat >"$t/record.json" <<'JSON'
{"gin": {"budget_exhausted": 5, "func_timeouts": 0}, "validator": {"budget_exhausted": 0, "func_timeouts": 0}}
JSON
run() { PATH="$t/bin:$PATH" RIVUS=$t/rivus BENCH_DEPS_BASELINE=$t/record.json "$@" scripts/ci/bench-deps.sh "$t/out" >"$t/log" 2>&1; }
run env STUB_GIN="4 5 0" STUB_ARGS="$t/args" || { cat "$t/log"; die "a run at the record failed"; }
grep -q '^validator analyze -detail summary -rules-exclude builtin:go/validator ' "$t/args" || die "the judged run of validator is not without its pack: $(cat "$t/args")"
grep -q '^validator analyze -detail summary \./\.\.\.$' "$t/args" || die "the run of validator with its pack is missing: $(cat "$t/args")"
grep -q '^| validator-pack | 0 |' "$t/out/summary.md" || die "the row of validator with its pack is not in the summary"
grep -q '^| gin | 4 | 5 | 0 | 7 | 9 | 3 | 5 | ok |' "$t/out/summary.md" || die "the row of gin is not in the summary: $(cat "$t/out/summary.md")"
cp "$t/out/summary.md" "$t/first.md"
run env STUB_GIN="4 5 0" || die "the second run failed"
cmp -s "$t/first.md" "$t/out/summary.md" || die "the second run gave another summary"
run env STUB_GIN="4 3 0" || die "a run below the record failed"
grep -q 'better than the record' "$t/out/summary.md" || die "a count below the record was not said"
run env STUB_GIN="4 6 0" || die "gin above the record failed the job (it is record only)"
grep -q 'record only' "$t/out/summary.md" || die "gin being record only is not in the summary"
grep -q '^| gin | 4 | 6 | 0 |' "$t/out/summary.md" || die "gin's numbers are not recorded"
run env STUB_VALIDATOR="0 0 1" && die "a func_timeouts above the record passed"
run env STUB_VALIDATOR="0 1 0" && die "a budget_exhausted above the record passed"
grep -q 'FAIL' "$t/out/summary.md" || die "the failure is not in the summary"
run env STUB_VALIDATOR="1 0 0" && die "an exit 1 passed"
run env STUB_GIN="4 5 0" BENCH_DEPS_BASELINE=$t/none.json && die "a missing record passed"
echo "bench-deps_test: ok" >&2
