#!/usr/bin/env bash
# Checks bench_ratchet_base of scripts/ci/lib.sh (the `-base` step of bench-flow.sh and bench-flow-default.sh) in a temporary repository with a fake benchcmp.
# Usage: scripts/ci/bench-ratchet-base_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/ratchet-base-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
# the fake benchcmp: prints its arguments and fails when the base file says "bad"
cat >"$t/benchcmp" <<'EOS'
#!/usr/bin/env bash
echo "benchcmp $*"
b=$3
grep -q bad "$b" && exit 3
exit 0
EOS
chmod +x "$t/benchcmp"
git init -q "$t/origin"
git -C "$t/origin" -c user.name=t -c user.email=t@t commit -q --allow-empty -m empty
mkdir -p "$t/origin/scripts/bench"
echo good >"$t/origin/scripts/bench/baseline.json"
git -C "$t/origin" add -A
git -C "$t/origin" -c user.name=t -c user.email=t@t commit -q -m base
base=$(git -C "$t/origin" rev-parse HEAD)
git -C "$t/origin" config uploadpack.allowAnySHA1InWant true
git clone -q "file://$t/origin" "$t/work"
mkdir "$t/tmp"
cd "$t/work"
run() { # <baseline> <missing>
  bench_ratchet_base "label" "$1" rows.tsv "$t/benchcmp" "$t/tmp" "$2"
}
want() { # <status> <text> ; checks $base_status and that $base_out contains <text>
  [ "$base_status" = "$1" ] || die "bench-ratchet-base: status $base_status, want $1 ($base_out)"
  case "$base_out" in *"$2"*) ;; *) die "bench-ratchet-base: '$base_out' lacks '$2'" ;; esac
}
unset BASE_SHA
run scripts/bench/baseline.json fail; want 0 "skipped (no BASE_SHA"
export BASE_SHA=$base
run scripts/bench/baseline.json fail; want 0 "benchcmp ratchet -base"
run scripts/bench/missing.json fail; want 1 "FAIL (could not get scripts/bench/missing.json"
run scripts/bench/missing.json skip; want 0 "skipped (the base commit has no"
# the subcommand of benchcmp (bench-combos.sh: combos-ratchet)
bench_ratchet_base "label" scripts/bench/baseline.json "" "$t/benchcmp" "$t/tmp" fail combos-ratchet; want 0 "benchcmp combos-ratchet -base"
echo bad >"$t/origin/scripts/bench/baseline.json"
git -C "$t/origin" -c user.name=t -c user.email=t@t commit -q -am bad
export BASE_SHA=$(git -C "$t/origin" rev-parse HEAD)
run scripts/bench/baseline.json fail; want 3 "-base"
export BASE_SHA=0000000000000000000000000000000000000000
run scripts/bench/baseline.json fail; want 1 "could not get the base commit"
echo "bench-ratchet-base_test: ok" >&2
