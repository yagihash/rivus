#!/usr/bin/env bash
# Checks scripts/ci/bench-group.sh with stubs for the two measuring scripts: what each item is given (the output directory, BENCH_COMBOS_DIR, BENCH_DEFAULT_PART),
# that a failed item does not stop the ones after it, and that a direction the language has no job for is skipped. Usage: scripts/ci/bench-group_test.sh
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/bench-groups.sh"
t=$(mktemp -d "$TMP_DIR/bench-group-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
cat >"$t/combos" <<'STUB'
#!/usr/bin/env bash
echo "combos $1 dir=$BENCH_COMBOS_DIR part=${BENCH_DEFAULT_PART:-}" >>"$LOG"
mkdir -p "$1"; echo x >"$1/f"
[ "${FAIL:-}" != "combos:$BENCH_COMBOS_DIR" ]
STUB
cat >"$t/default" <<'STUB'
#!/usr/bin/env bash
echo "default $1 part=$BENCH_DEFAULT_PART dir=${BENCH_COMBOS_DIR:-}" >>"$LOG"
mkdir -p "$1"; echo x >"$1/f"
[ "${FAIL:-}" != "default:$BENCH_DEFAULT_PART" ]
STUB
chmod +x "$t/combos" "$t/default"
export LOG=$t/log BENCH_GROUP_COMBOS=$t/combos BENCH_GROUP_DEFAULT=$t/default
run() { : >"$LOG"; BENCH_LANGS=$1 scripts/ci/bench-group.sh "$2" "$t/out" 2>/dev/null; }

# g1 of go: every item, each into a directory of its own with the part it names
run go g1 || die "g1 of go failed"
want='combos '$t'/out/combos-xmod dir=xmod part=
combos '$t'/out/combos-nest dir=nest part=
default '$t'/out/default-ret part=ret dir=
default '$t'/out/default-nest part=nest dir='
[ "$(cat "$LOG")" = "$want" ] || die "g1 of go ran:
$(cat "$LOG")"
[ -f "$t/out/combos-xmod/f" ] && [ -f "$t/out/default-nest/f" ] || die "the output directories are not made"
# the same again gives the same (idempotent: the directories are written again, not added to)
run go g1 || die "the second run of g1 failed"
[ "$(cat "$LOG")" = "$want" ] || die "the second run of g1 differs"

# a failed item fails the group but the items after it run
FAIL=combos:xmod run go g1 && die "a failed item did not fail the group"
[ "$(wc -l <"$LOG" | tr -d ' ')" = 4 ] || die "an item after the failed one did not run: $(cat "$LOG")"

# rows is a part of its own: it never gets a BENCH_COMBOS_DIR
run dart g2 || die "g2 of dart failed"
grep -q "default $t/out/default-rows part=rows dir=$" "$LOG" || die "rows was given a direction: $(cat "$LOG")"

# every group runs for every language, and nothing runs twice across the groups of a language
for l in go dart rust; do
  : >"$LOG"
  for g in $(bench_groups); do BENCH_LANGS=$l scripts/ci/bench-group.sh "$g" "$t/out" 2>/dev/null || die "$g of $l failed"; done
  [ "$(wc -l <"$LOG" | tr -d ' ')" = 13 ] || die "$l ran $(wc -l <"$LOG") items, not 13"
  [ "$(sort "$LOG" | uniq -d | wc -l | tr -d ' ')" = 0 ] || die "$l ran an item twice"
done

# the refusals
BENCH_LANGS=go scripts/ci/bench-group.sh nope "$t/out" 2>/dev/null && die "an unknown group was accepted"
BENCH_LANGS=go,dart scripts/ci/bench-group.sh g1 "$t/out" 2>/dev/null && die "two languages were accepted"
BENCH_LANGS= scripts/ci/bench-group.sh g1 "$t/out" 2>/dev/null && die "no language was accepted"
echo "bench-group_test: ok" >&2
