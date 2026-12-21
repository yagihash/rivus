#!/usr/bin/env bash
# The watch of the work limits on small programs that use well-known dependencies. Usage: scripts/ci/bench-deps.sh [output directory (default: bench-out/deps)]
# Each directory of testdata/go-deps is a module of about thirty lines (go.mod and go.sum; the dependency's body is read and the flags are the default ones: this is what a user runs).
# The dependencies are fetched with `go mod download`, then `rivus analyze -detail summary ./...` runs there; exit 0 (complete) and 4 (incomplete: a limit was reached) are both read,
# any other exit fails. The stats of each program go to <dir>/<program>.json and <dir>/summary.md. budget_exhausted and func_timeouts must not be above scripts/bench/deps.json (the
# values of main: a program that has a limit reached is listed there with its count); adds_max_single_run, the adds total and the time are recorded and never judged.
# A count below the record passes, and the summary says so (the record is lowered by hand). RIVUS and BENCH_DEPS_BASELINE name the binary and the record (for the test).
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/deps}
baseline=${BENCH_DEPS_BASELINE:-scripts/bench/deps.json}
rivus=${RIVUS:-$ROOT/rivus}
command -v jq >/dev/null || die "jq is not installed"
[ -s "$baseline" ] || die "$baseline is missing or empty"
if [ ! -x "$rivus" ]; then
  [ -z "${RIVUS:-}" ] || die "$rivus is not an executable"
  make build
fi
rm -rf "$out"
mkdir -p "$out"
status=0 n=0
{
  printf '# rivus: small programs with well-known dependencies\n\n'
  printf '| program | exit | budget_exhausted | func_timeouts | adds_max_single_run | adds_total | functions | duration_ms | verdict |\n'
  printf '|---|---|---|---|---|---|---|---|---|\n'
} >"$out/summary.md"
for dir in "$ROOT"/testdata/go-deps/*/; do
  name=$(basename "$dir")
  json=$out/$name.json
  echo "::group::deps $name" >&2
  (cd "$dir" && go mod download) || die "go mod download failed in $dir"
  rc=0
  (cd "$dir" && "$rivus" analyze -detail summary ./...) >"$json" 2>"$out/$name.err" || rc=$?
  tail -n 5 "$out/$name.err" >&2
  echo "::endgroup::" >&2
  case "$rc" in 0 | 4) ;; *) die "$name: rivus analyze exited $rc (see the log above)" ;; esac
  # PROBE (investigation, not for main): the same facts per run, and a second run with -pass-stats for the slowest functions.
  jq -c '{probe: "run1", program: "'"$name"'", exit: '"$rc"', stats: (.stats | {budget_exhausted, func_timeouts, adds_max_single_run, adds_total, summary_elems, findings_built, functions, duration_ms, func_timeout_overshoot_ms}), findings: ((.findings // []) | length), cut: .summary.functions_cut}' "$json" >&2 || true
  if [ "$name" = gin ]; then
    rc2=0
    (cd "$dir" && "$rivus" analyze -detail summary -pass-stats ./...) >"$out/$name.ps.json" 2>/dev/null || rc2=$?
    jq -c '{probe: "run2-pass-stats", exit: '"$rc2"', stats: (.stats | {budget_exhausted, func_timeouts, adds_max_single_run, adds_total, summary_elems, duration_ms}), cut: .summary.functions_cut, slowest: .stats.slowest_funcs}' "$out/$name.ps.json" >&2 || true
  fi
  stats=$(jq -c '.stats | {budget_exhausted, func_timeouts, adds_max_single_run, adds_total, functions, duration_ms}' "$json") || die "$name: no stats in the output"
  b=$(jq -r '.budget_exhausted // "x"' <<<"$stats") f=$(jq -r '.func_timeouts // "x"' <<<"$stats") fn=$(jq -r '.functions // 0' <<<"$stats")
  case "$b$f" in *[!0-9]*) die "$name: the stats have no budget_exhausted or func_timeouts: $stats" ;; esac
  need_nonzero "$name: functions analysed" "$fn"
  wb=$(jq -r --arg n "$name" '.[$n].budget_exhausted // "x"' "$baseline") wf=$(jq -r --arg n "$name" '.[$n].func_timeouts // "x"' "$baseline")
  case "$wb$wf" in *[!0-9]*) die "$name: $baseline has no budget_exhausted or func_timeouts for it" ;; esac
  verdict=ok
  if [ "$b" -gt "$wb" ] || [ "$f" -gt "$wf" ]; then
    verdict="FAIL (record: budget_exhausted $wb, func_timeouts $wf)"
    status=1
  elif [ "$b" -lt "$wb" ] || [ "$f" -lt "$wf" ]; then
    verdict="better than the record ($wb, $wf): lower scripts/bench/deps.json"
  fi
  printf '| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n' "$name" "$rc" "$b" "$f" "$(jq -r .adds_max_single_run <<<"$stats")" \
    "$(jq -r .adds_total <<<"$stats")" "$fn" "$(jq -r .duration_ms <<<"$stats")" "$verdict" >>"$out/summary.md"
  n=$((n + 1))
done
need_nonzero "programs measured" "$n"
cat "$out/summary.md" >&2
[ "$status" -eq 0 ] || die "a program reached a work limit more than the record allows (see $out/summary.md)"
