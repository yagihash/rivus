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
grep -rq unused "$b" && echo "  WARNING: an entry of scripts/bench/loosen.json was not used (it does not match the base and this change, or it is for another pull request; remove it): x"
grep -rq bad "$b" && exit 3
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
# an entry of loosen.json that nothing used is put at the top of base_out
echo unused >"$t/origin/scripts/bench/baseline.json"
git -C "$t/origin" -c user.name=t -c user.email=t@t commit -q -am unused
export BASE_SHA=$(git -C "$t/origin" rev-parse HEAD)
run scripts/bench/baseline.json fail; want 0 "WARNING: label: an entry of scripts/bench/loosen.json was not used"
case "$base_out" in "**WARNING"*) ;; *) die "bench-ratchet-base: the warning is not at the top ($base_out)" ;; esac
echo bad >"$t/origin/scripts/bench/baseline.json"
git -C "$t/origin" -c user.name=t -c user.email=t@t commit -q -am bad
export BASE_SHA=$(git -C "$t/origin" rev-parse HEAD)
run scripts/bench/baseline.json fail; want 3 "-base"
export BASE_SHA=0000000000000000000000000000000000000000
run scripts/bench/baseline.json fail 2>/dev/null; want 1 "could not get the base commit"   # the fetch of a commit that does not exist prints "not our ref" to stderr: expected here
# A pull request made on an old base, after which main took in changes of scripts/ci/ and .github/ and rewrote the baseline: the checkout is the merge commit
# (depth 1) and $BASE_SHA is still the old base. The change itself is only scripts/benchcmp/, so the mode is warn, and the baseline of the base is main's.
cd "$t"
g() { git -C "$t/o2" -c user.name=t -c user.email=t@t "$@"; }
git init -q -b main "$t/o2"
mkdir -p "$t/o2/scripts/bench" "$t/o2/scripts/benchcmp"
echo good >"$t/o2/scripts/bench/baseline.json"
g add -A; g commit -q -m base
old=$(g rev-parse HEAD)
g checkout -q -b pr
echo x >"$t/o2/scripts/benchcmp/x.go"; g add -A; g commit -q -m pr
g checkout -q main
mkdir -p "$t/o2/scripts/ci" "$t/o2/.github/workflows"
echo y >"$t/o2/scripts/ci/pages.sh"; echo y >"$t/o2/.github/workflows/pages.yml"; echo bad >"$t/o2/scripts/bench/baseline.json"
g add -A; g commit -q -m main-moves
g checkout -q -b merge
g merge -q --no-ff -m merge pr
g config uploadpack.allowAnySHA1InWant true
git clone -q --depth=1 --branch merge "file://$t/o2" "$t/work2"
cd "$t/work2"
export BASE_SHA=$old
run scripts/bench/baseline.json fail
want 3 "-warn"   # the fake benchcmp fails on main's baseline ("bad"), which proves the base file is main's, not the old base's
# a change of the pull request itself under scripts/ci/bench-*.sh stays fail
cd "$t/o2"; g checkout -q pr; mkdir -p scripts/ci; echo z >scripts/ci/bench-x.sh; g add -A; g commit -q -m pr2
g checkout -q -b merge2 main; g merge -q --no-ff -m merge2 pr
rm -rf "$t/work3"; git clone -q --depth=1 --branch merge2 "file://$t/o2" "$t/work3"
cd "$t/work3"
run scripts/bench/baseline.json fail
case "$base_out" in *-warn*) die "bench-ratchet-base: warn for a change of scripts/ci/bench-*.sh ($base_out)" ;; esac
# A baseline that is a directory (scripts/bench/baselines/<measure>) is taken out of the base whole; a base from before the split has none (see below)
# (the fake benchcmp reads $3, so a directory with "bad" in a file of it fails)
cd "$t"
h() { git -C "$t/o3" -c user.name=t -c user.email=t@t "$@"; }
git init -q -b main "$t/o3"
mkdir -p "$t/o3/scripts/bench"
echo old >"$t/o3/scripts/bench/calls-baseline.json"
h add -A; h commit -q -m legacy
legacy=$(h rev-parse HEAD)
mkdir -p "$t/o3/scripts/bench/baselines/calls"
git -C "$t/o3" rm -q scripts/bench/calls-baseline.json
echo good >"$t/o3/scripts/bench/baselines/calls/go.json"; echo bad >"$t/o3/scripts/bench/baselines/calls/rust.json"
h add -A; h commit -q -m split
split=$(h rev-parse HEAD)
h config uploadpack.allowAnySHA1InWant true
rm -rf "$t/work4"; git clone -q "file://$t/o3" "$t/work4"
cd "$t/work4"
export BASE_SHA=$split
bench_ratchet_base "label" scripts/bench/baselines/calls "" "$t/benchcmp" "$t/tmp" skip; want 3 "-base $t/tmp/base-calls"
# a base from before the split has no such directory: nothing to compare with (skip), or a failure when the baseline is required
export BASE_SHA=$legacy
mkdir "$t/tmp2"
bench_ratchet_base "label" scripts/bench/baselines/calls "" "$t/benchcmp" "$t/tmp2" skip; want 0 "skipped (the base commit has no scripts/bench/baselines/calls)"
bench_ratchet_base "label" scripts/bench/baselines/calls "" "$t/benchcmp" "$t/tmp2" fail; want 1 "FAIL (could not get scripts/bench/baselines/calls"
# an extraction that fails is a failure, never a pass without the comparison
export BASE_SHA=$split
mkdir "$t/badbin" "$t/tmp3"
printf '#!/bin/sh\nexit 1\n' >"$t/badbin/tar"; chmod +x "$t/badbin/tar"
PATH="$t/badbin:$PATH" bench_ratchet_base "label" scripts/bench/baselines/calls "" "$t/benchcmp" "$t/tmp3" skip; want 1 "FAIL (could not get scripts/bench/baselines/calls"
# the words of tar are kept in the FAIL line
printf '#!/bin/sh\necho boom-from-tar >&2\nexit 1\n' >"$t/badbin/tar"
mkdir "$t/tmp4"
PATH="$t/badbin:$PATH" bench_ratchet_base "label" scripts/bench/baselines/calls "" "$t/benchcmp" "$t/tmp4" skip; want 1 "boom-from-tar"
# a tar that fails once: the second try takes the baseline out and the comparison runs
real_tar=$(command -v tar)
mkdir "$t/flaky" "$t/tmp5"
printf '#!/bin/sh\nif [ ! -e "%s" ]; then : >"%s"; exit 1; fi\nexec "%s" "$@"\n' "$t/flaky/once" "$t/flaky/once" "$real_tar" >"$t/flaky/tar"; chmod +x "$t/flaky/tar"
PATH="$t/flaky:$PATH" bench_ratchet_base "label" scripts/bench/baselines/calls "" "$t/benchcmp" "$t/tmp5" skip; want 3 "-base $t/tmp5/base-calls"
echo "bench-ratchet-base_test: ok" >&2
