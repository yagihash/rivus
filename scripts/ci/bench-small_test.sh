#!/usr/bin/env bash
# Checks scripts/ci/bench-small.sh with stubs for the measuring scripts: what each item is given (the output directory and, for the flow with the default flags, the part), that a failed
# item does not stop the ones after it, and that an item that exits 0 and writes nothing fails. Usage: scripts/ci/bench-small_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/bench-small-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
cat >"$t/default" <<'STUB'
#!/usr/bin/env bash
echo "default $1 part=$BENCH_DEFAULT_PART" >>"$LOG"
mkdir -p "$1"; [ "${EMPTY:-}" = "default:$BENCH_DEFAULT_PART" ] || echo x >"$1/f"
[ "${FAIL:-}" != "default:$BENCH_DEFAULT_PART" ]
STUB
for k in programs axes codegen; do
  cat >"$t/$k" <<STUB
#!/usr/bin/env bash
echo "$k \$1 part=\${BENCH_DEFAULT_PART:-}" >>"\$LOG"
mkdir -p "\$1"; [ "\${EMPTY:-}" = $k ] || echo x >"\$1/f"
[ "\${FAIL:-}" != $k ]
STUB
done
cat >"$t/deps" <<'STUB'
#!/usr/bin/env bash
echo "deps $1" >>"$LOG"
mkdir -p "$1"; echo x >"$1/f"
[ "${FAIL:-}" != deps ]
STUB
chmod +x "$t/deps" "$t/default" "$t/programs" "$t/axes" "$t/codegen"
export LOG=$t/log BENCH_SMALL_DEFAULT=$t/default BENCH_SMALL_PROGRAMS=$t/programs BENCH_SMALL_AXES=$t/axes BENCH_SMALL_CODEGEN=$t/codegen BENCH_SMALL_DEPS_CMD=$t/deps BENCH_LANGS=go BENCH_SMALL_DEPS=false
run() { : >"$LOG"; scripts/ci/bench-small.sh "$t/out" 2>/dev/null; }

run || die "the run failed"
want='default '$t'/out/default-rows part=rows
default '$t'/out/default-ret part=ret
default '$t'/out/default-nest part=nest
default '$t'/out/default-try part=try
programs '$t'/out/programs part=
axes '$t'/out/axes part=
codegen '$t'/out/codegen part='
[ "$(cat "$LOG")" = "$want" ] || die "ran:
$(cat "$LOG")"
# the same again gives the same
run || die "the second run failed"
[ "$(cat "$LOG")" = "$want" ] || die "the second run differs"
# a failed item fails the job but the ones after it run
FAIL=default:ret run && die "a failed item did not fail the job"
[ "$(wc -l <"$LOG" | tr -d ' ')" = 7 ] || die "an item after the failed one did not run"
# an item that exits 0 and writes nothing fails
for k in default:nest default:try programs axes codegen; do
  EMPTY=$k run && die "an item with no output ($k) passed"
done
# the default flags left out: the other three still run
: >"$LOG"; BENCH_SMALL_FLOW_DEFAULT=false scripts/ci/bench-small.sh "$t/out" 2>/dev/null || die "the run without the default flags failed"
[ "$(cat "$LOG")" = "programs $t/out/programs part=
axes $t/out/axes part=
codegen $t/out/codegen part=" ] || die "without the default flags ran:
$(cat "$LOG")"
# the watch of the dependencies: Go only, and only when it is wanted
: >"$LOG"; BENCH_SMALL_DEPS=true scripts/ci/bench-small.sh "$t/out" 2>/dev/null || die "the run with the deps failed"
[ "$(tail -n 1 "$LOG")" = "deps $t/out/deps" ] || die "the deps item did not run last:
$(cat "$LOG")"
: >"$LOG"; BENCH_LANGS=dart BENCH_SMALL_DEPS=true scripts/ci/bench-small.sh "$t/out" 2>/dev/null || die "the run of dart failed"
! grep -q '^deps' "$LOG" || die "the deps item ran for dart"
FAIL=deps BENCH_SMALL_DEPS=true run && die "a failed deps item did not fail the job"
# auto: main always; a pull request only for the models, the packs and the watch itself
: >"$LOG"; env -u BASE_SHA BENCH_SMALL_DEPS=auto scripts/ci/bench-small.sh "$t/out" 2>/dev/null || die "the run on main failed"
grep -q '^deps' "$LOG" || die "main did not run the deps item"
# the refusals
BENCH_LANGS=go,dart scripts/ci/bench-small.sh "$t/out" 2>/dev/null && die "two languages were accepted"
BENCH_LANGS= scripts/ci/bench-small.sh "$t/out" 2>/dev/null && die "no language was accepted"
echo "bench-small_test: ok" >&2
