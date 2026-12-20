#!/usr/bin/env bash
# Checks scripts/bench/precheck.sh in a temporary repository with stubs for the scripts it runs (scripts/ci/bench-flow.sh and bench-combos-measure.sh log what
# they were given): -l, -p and -d, the default language selection (committed and uncommitted changes against a merge base it fetched), the exit status of a
# failing part, and that a second run gives the same result; -only (the cells, and its bad arguments), -t (a cell over it is failed and stopped with its children
# and grandchildren) and a signal before the end (exit 124, nothing left running). Usage: scripts/bench/precheck_test.sh
source "$(dirname "$0")/../ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/precheck-test.XXXXXX")
trap 'chmod -R u+w "$t" 2>/dev/null; rm -rf "$t"' EXIT
src=$ROOT
# the lock of the machine is a directory of this test, never the real one
export PRECHECK_LOCK_DIR=$t/lock PRECHECK_LOCK_BEAT=1
g() { git -C "$t/w" -c user.name=t -c user.email=t@t "$@"; }
git init -q --bare -b main "$t/origin.git"
git clone -q "$t/origin.git" "$t/w" 2>/dev/null
mkdir -p "$t/w/scripts/bench" "$t/w/scripts/ci" "$t/w/extractor/rust"
cp "$src/scripts/bench/precheck.sh" "$t/w/scripts/bench/"
cp "$src/scripts/ci/combo-dirs.sh" "$src/scripts/ci/bench-langs.sh" "$t/w/scripts/ci/"
cat >"$t/w/scripts/ci/bench-flow.sh" <<'EOS'
#!/usr/bin/env bash
echo "flow langs=$BENCH_LANGS base=${BASE_SHA:-} out=$1" >>"$PRECHECK_LOG"
[ -z "${PRECHECK_FAIL_FLOW:-}" ]
EOS
cat >"$t/w/scripts/ci/bench-combos-measure.sh" <<'EOS'
#!/usr/bin/env bash
echo "combos lang=$BENCH_LANGS dir=$BENCH_COMBOS_DIR out=$1" >>"$PRECHECK_LOG"
EOS
chmod +x "$t/w/scripts/ci/"*.sh "$t/w/scripts/bench/precheck.sh"
echo go >"$t/w/README"
echo 'channel = "nightly"' >"$t/w/extractor/rust/rust-toolchain.toml"
g add -A; g commit -q -m base; g push -q origin HEAD:main 2>/dev/null
g fetch -q origin
pc() { # pc <args...>: runs precheck with a fresh log; the log is $t/log
  : >"$t/log"
  (cd "$t/w" && PRECHECK_LOG="$t/log" scripts/bench/precheck.sh "$@" 2>"$t/err")
}
# -l, -p, -d
pc -l go -p combos -d arg,ret "$t/o" || die "-l go -p combos -d arg,ret failed: $(cat "$t/err")"
[ "$(cat "$t/log")" = "combos lang=go dir=arg out=$t/o/combos-go-arg
combos lang=go dir=ret out=$t/o/combos-go-ret" ] || die "-l/-p/-d were not read: $(cat "$t/log")"
first=$(cat "$t/log")
pc -l go -p combos -d arg,ret "$t/o" || die "the second run failed"
[ "$(cat "$t/log")" = "$first" ] || die "a second run gave another result: $(cat "$t/log")"
pc -l go,rust -p flow "$t/o" || die "-p flow failed"
[ "$(cat "$t/log")" = "flow langs=go,rust base=$(g rev-parse HEAD) out=$t/o/flow" ] || die "-p flow ran the wrong thing: $(cat "$t/log")"
pc -l rust -p combos "$t/o" || die "default directions failed"
[ "$(grep -c '^combos lang=rust' "$t/log")" = 7 ] || die "rust has not the 7 directions of combo-dirs.sh: $(cat "$t/log")"
# a failing part does not stop the others and gives 1
PRECHECK_FAIL_FLOW=1 pc -l go -p flow,combos -d arg "$t/o" && die "a failing part gave 0"
grep -q '^combos lang=go dir=arg' "$t/log" || die "a failing flow stopped the combos"
grep -q 'FAILED' "$t/err" || die "the failure was not named"
# a bad option gives 2
pc -x 2>/dev/null && die "a bad option passed"
# the default selection: a committed change of the rust extractor picks rust only; an uncommitted one of the dart extractor adds dart
mkdir -p "$t/w/extractor/dart"
echo x >"$t/w/extractor/rust/a.rs"; g add -A; g commit -q -m rust
pc -p flow "$t/o" || die "default selection failed"
grep -q 'flow langs=rust ' "$t/log" || die "a committed rust change did not select rust only: $(cat "$t/log")"
echo x >"$t/w/extractor/dart/a.dart"   # untracked
pc -p flow "$t/o" || die "default selection with an untracked file failed"
grep -q 'flow langs=dart,rust \|flow langs=rust,dart ' "$t/log" || die "an uncommitted (untracked) dart file was not selected: $(cat "$t/log")"
rm "$t/w/extractor/dart/a.dart"
echo y >>"$t/w/extractor/rust/a.rs"; echo z >"$t/w/README"
# a modified tracked file: README is not tied to a language
pc -p flow "$t/o" || die "default selection with a modified file failed"
grep -q 'flow langs=go,dart,rust ' "$t/log" || die "an uncommitted change of a tracked file (README) did not select every language: $(cat "$t/log")"
# the base is fetched: origin/main moves to a commit that appeared on the remote since the last fetch
git clone -q "$t/origin.git" "$t/other" 2>/dev/null
git -C "$t/other" -c user.name=t -c user.email=t@t commit -q --allow-empty -m newer && git -C "$t/other" push -q origin HEAD:main 2>/dev/null
pc -l go -p flow "$t/o" || die "run after origin moved failed"
want=$(git -C "$t/origin.git" rev-parse main)
grep -q "base=" "$t/log" || die "no BASE_SHA"
[ "$(g rev-parse origin/main)" = "$want" ] || die "origin/main was not fetched"
# a pub cache that cannot be written is copied (the file mode stands for a sandbox: dart pub would fail on active_roots); one that can be written is used as it is
mkdir -p "$t/ro/hosted" "$t/ro/hosted-hashes"; echo pkg >"$t/ro/hosted/p"; echo hashes >"$t/ro/hosted-hashes/h"; chmod -R a-w "$t/ro"
cat >"$t/w/scripts/ci/bench-flow.sh" <<'EOS'
#!/usr/bin/env bash
echo "pub=${PUB_CACHE:-}" >>"$PRECHECK_LOG"
if [ -n "${PUB_CACHE:-}" ]; then : >"$PUB_CACHE/active_roots" && : >"$PUB_CACHE/hosted-hashes/new" && cat "$PUB_CACHE/hosted/p" "$PUB_CACHE/hosted-hashes/h" >>"$PRECHECK_LOG"; [ ! -L "$PUB_CACHE/hosted" ] || echo linked >>"$PRECHECK_LOG"; fi
EOS
pc_pub() { PUB_CACHE=$1 pc -l dart -p flow "$t/o"; }
pc_pub "$t/ro" || die "a read-only pub cache stopped precheck: $(cat "$t/err")"
grep -q "^pub=$t/ro\$" "$t/log" && die "the read-only pub cache was used as it is"
grep -q '^pkg$' "$t/log" || die "the copy of the pub cache lacks its content: $(cat "$t/log")"
grep -q '^hashes$' "$t/log" || die "what pub may write (hosted-hashes) was not copied: $(cat "$t/log")"
grep -q '^linked$' "$t/log" || die "hosted was copied, not linked: $(cat "$t/log")"
grep -q 'pub cache .* is read-only' "$t/err" || die "the copy was not said"
pc_pub "$t/ro" || die "the second run with a read-only pub cache failed"
[ "$(cat "$t/ro/hosted/p")" = pkg ] && [ ! -e "$t/ro/active_roots" ] || die "the original pub cache was changed"
mkdir -p "$t/rw/hosted"; echo pkg >"$t/rw/hosted/p"
pc_pub "$t/rw" || die "a writable pub cache failed"
grep -q "^pub=$t/rw\$" "$t/log" || die "a writable pub cache was not used as it is: $(cat "$t/log")"
# a relative PUB_CACHE (relative to the repository, where precheck runs): the links of the copy must resolve, and a second run gives the same
pc_pub "../ro" || die "a relative read-only pub cache stopped precheck (broken link?): $(cat "$t/err")"
grep -q '^pkg$' "$t/log" && grep -q '^linked$' "$t/log" || die "the copy of a relative pub cache lacks its content or link: $(cat "$t/log")"
first=$(grep -v "^pub=" "$t/log")
pc_pub "../ro" || die "the second run with a relative pub cache failed"
[ "$(grep -v "^pub=" "$t/log")" = "$first" ] || die "a second run with a relative pub cache gave another result: $(cat "$t/log")"
# CDPATH exported, with a directory of the same name in it: cd would search it and print where it went, which must neither change which cache is
# meant (the one relative to the repository) nor put a second line into the path the links of the copy point at
mkdir -p "$t/cdp/rel-ro/hosted" "$t/w/rel-ro/hosted" "$t/w/rel-ro/hosted-hashes"; echo wrong >"$t/cdp/rel-ro/hosted/p"
echo pkg >"$t/w/rel-ro/hosted/p"; echo hashes >"$t/w/rel-ro/hosted-hashes/h"; chmod -R a-w "$t/w/rel-ro"
export CDPATH=$t/cdp
pc_pub "rel-ro" || die "a relative pub cache with CDPATH set stopped precheck: $(cat "$t/err")"
grep -q '^pkg$' "$t/log" && grep -q '^linked$' "$t/log" || die "with CDPATH set the copy lacks its content or link: $(cat "$t/log")"
grep -q '^wrong$' "$t/log" && die "with CDPATH set the cache of CDPATH was used: $(cat "$t/log")"
first=$(grep -v "^pub=" "$t/log")
pc_pub "rel-ro" || die "the second run with CDPATH set failed"
[ "$(grep -v "^pub=" "$t/log")" = "$first" ] || die "a second run with CDPATH set gave another result: $(cat "$t/log")"
unset CDPATH
chmod -R u+w "$t/w/rel-ro"
chmod -R u+w "$t/ro"
# the self-analysis part: a time over 187 s only warns; summary_elems over the limit fails; against the base (a stub `go` that answers by the directory it runs in:
# the base is extracted under self-base), more than 5% warns, more than 15% fails, unless summary_elems per function did not grow
mkdir -p "$t/stub"
cat >"$t/stub/go" <<'EOS'
#!/usr/bin/env bash
case $PWD in
  *self-base*) elems=$STUB_BASE_ELEMS funcs=$STUB_BASE_FUNCS ;;
  *) elems=$STUB_ELEMS funcs=$STUB_FUNCS ;;
esac
echo "    determinism_test.go:1: finished: passes=4 summary_elems=${elems}${funcs:+ functions=${funcs}}"
echo "--- PASS: TestSelfAnalysisConverges (${STUB_SECS}s)"
EOS
chmod +x "$t/stub/go"
# self <secs> <elems> <funcs> <base elems> <base funcs>
self() { PATH="$t/stub:$PATH" STUB_SECS=$1 STUB_ELEMS=$2 STUB_FUNCS=$3 STUB_BASE_ELEMS=$4 STUB_BASE_FUNCS=$5 pc -l go -p self "$t/o"; }
self 124.90 100133 4000 100133 4000 || die "a self-analysis within the limits failed: $(cat "$t/err")"
self 467.00 100133 4000 100133 4000 || die "a slow self-analysis failed (the time must only warn): $(cat "$t/err")"
grep -q 'warning: 467.00 s is above 187 s' "$t/err" || die "the slow time was not warned about: $(cat "$t/err")"
self 124.90 193001 4000 193001 4000 && die "summary_elems over the limit passed"
grep -q 'summary_elems is over the limit' "$t/err" || die "the elems failure was not named: $(cat "$t/err")"
self 80 154500 4074 154000 4070 || die "the same size failed: $(cat "$t/err")"
grep -q 'per function' "$t/err" || die "the per function value was not printed: $(cat "$t/err")"
grep -q 'warning: summary_elems grew' "$t/err" && die "a growth under 5% was warned about"
self 80 107000 4000 100000 4000 || die "+7% failed (it must only warn): $(cat "$t/err")"
grep -q 'warning: summary_elems grew 7.0%' "$t/err" || die "+7% was not warned about: $(cat "$t/err")"
self 80 116000 4000 100000 4000 && die "+16% with the same functions passed"
grep -q "user's approval is needed" "$t/err" || die "the +16% failure was not named: $(cat "$t/err")"
self 80 115000 4000 100000 4000 || die "+15% failed (the failure is above 15%): $(cat "$t/err")"
# the code grew, not the work for each function: +29% in summary_elems, +29% in functions
self 80 129000 5160 100000 4000 || die "growth with the code failed: $(cat "$t/err")"
grep -q 'not per function' "$t/err" || die "growth with the code was not told: $(cat "$t/err")"
# more functions, and more for each one
self 80 129000 4400 100000 4000 && die "+29% with a heavier function passed"
# the base cannot say its functions: the ratio alone judges
self 80 129000 4400 100000 "" && die "+29% with no base functions passed"
# the base's numbers given by the caller are used as they are (no second test run)
SELF_BASE_ELEMS=100000 SELF_BASE_FUNCS=4000 self 80 129000 5160 999999 1 || die "the given base was not used: $(cat "$t/err")"
cat >"$t/w/scripts/ci/bench-flow.sh" <<'EOS'
#!/usr/bin/env bash
echo "flow langs=$BENCH_LANGS base=${BASE_SHA:-} out=$1" >>"$PRECHECK_LOG"
EOS
# the default parts: self runs for a diff under cmd/rivus, internal/packs, internal/model/builtin (and the ones it had), and not for another
for f in cmd/rivus/x.go internal/packs/files/x.yaml internal/model/builtin/x.yaml internal/taint/x.go docs/x.go; do
  mkdir -p "$t/w/$(dirname "$f")"; echo x >"$t/w/$f"
  PATH="$t/stub:$PATH" STUB_SECS=1 STUB_ELEMS=1000 STUB_FUNCS=10 STUB_BASE_ELEMS=1000 STUB_BASE_FUNCS=10 pc -l go "$t/o" || die "the default parts failed for $f: $(cat "$t/err")"
  case $f in docs/*) grep -q 'self-analysis:' "$t/err" && die "self ran for $f" ;; *) grep -q 'self-analysis:' "$t/err" || die "self did not run for $f" ;; esac
  rm -f "$t/w/$f"
done
# -only: the cells and nothing else; flow per language; a cell CI does not measure, a mix with -l/-p/-d and a bad -t give 2
pc -only go:async,rust:flow "$t/o" || die "-only failed: $(cat "$t/err")"
[ "$(cat "$t/log")" = "combos lang=go dir=async out=$t/o/combos-go-async
flow langs=rust base=$(g merge-base origin/main HEAD) out=$t/o/flow-rust" ] || die "-only ran the wrong cells: $(cat "$t/log")"
pc -only go:async,rust:flow "$t/o" >/dev/null 2>&1; first=$(cat "$t/log")
pc -only go:async,rust:flow "$t/o" || die "second -only failed"; [ "$(cat "$t/log")" = "$first" ] || die "a second -only run gave another result"
for bad in "-only go:nope" "-only python:arg" "-only go" "-only go:arg -l go" "-only go:arg -p flow" "-only go:arg -d arg" "-only"; do
  rc=0; pc $bad "$t/o" 2>/dev/null || rc=$?; [ $rc -eq 2 ] || die "'$bad' did not give 2"
done
rc=0; pc -only go:arg -t abc "$t/o" 2>/dev/null || rc=$?; [ $rc -eq 2 ] || die "a bad -t did not give 2"
# the union of the cells is a full run
pc -l go -p combos "$t/o" || die "full combos failed"; full=$(sort "$t/log" | sed 's/ out=.*//')
pc -only go:arg,go:ret,go:xmod,go:async,go:dyn,go:nest,go:try "$t/o" || die "-only all cells failed"
[ "$(sort "$t/log" | sed 's/ out=.*//')" = "$full" ] || die "the cells are not the full run"
# a cell over -t is failed ("did not finish"), not passed, and the others still run
cat >"$t/w/scripts/ci/bench-combos-measure.sh" <<'EOS'
#!/usr/bin/env bash
echo "combos lang=$BENCH_LANGS dir=$BENCH_COMBOS_DIR" >>"$PRECHECK_LOG"
[ "$BENCH_COMBOS_DIR" != async ] || sleep 30
EOS
pc -only go:async,go:arg -t 1 "$t/o" && die "a cell over -t gave 0"
grep -q 'did not finish within 1 s' "$t/err" || die "the timeout was not named: $(cat "$t/err")"
grep -q 'dir=arg' "$t/log" || die "a timed out cell stopped the next one"
# a signal before the end is not a pass (exit 124)
(cd "$t/w" && PRECHECK_LOG="$t/log" exec scripts/bench/precheck.sh -only go:async "$t/o" 2>"$t/err") & pp=$!
sleep 1; kill -TERM "$pp"; rc=0; wait "$pp" || rc=$?; [ $rc -eq 124 ] || die "a signal did not give 124"
grep -q 'did not finish' "$t/err" || die "the signal was not named"
# -only without its argument (and with no output directory after it) is a usage error
rc=0; (cd "$t/w" && scripts/bench/precheck.sh -only 2>/dev/null) || rc=$?; [ $rc -eq 2 ] || die "-only with no argument did not give 2"
# a timed out cell leaves no child and no grandchild (the fake cell starts both and records their pids)
cat >"$t/w/scripts/ci/bench-combos-measure.sh" <<'EOS'
#!/usr/bin/env bash
( sleep 60 & echo $! >>"$PRECHECK_PIDS"; wait ) &
echo $! >>"$PRECHECK_PIDS"
wait
EOS
alive() { local p; for p in $(cat "$t/pids"); do kill -0 "$p" 2>/dev/null && echo "$p"; done; return 0; }
: >"$t/pids"
(cd "$t/w" && PRECHECK_PIDS="$t/pids" PRECHECK_LOG="$t/log" scripts/bench/precheck.sh -only go:arg -t 1 "$t/o" 2>"$t/err") && die "a cell over -t gave 0"
[ "$(wc -l <"$t/pids" | tr -d ' ')" = 2 ] || die "the fake cell did not start a child and a grandchild: $(cat "$t/pids")"
[ -z "$(alive)" ] || die "processes of a timed out cell are still alive: $(alive)"
# the same for a signal
: >"$t/pids"
(cd "$t/w" && PRECHECK_PIDS="$t/pids" PRECHECK_LOG="$t/log" exec scripts/bench/precheck.sh -only go:arg "$t/o" 2>"$t/err") & pp=$!
sleep 2; kill -TERM "$pp"; rc=0; wait "$pp" || rc=$?; [ $rc -eq 124 ] || die "a signal during a cell did not give 124 (got $rc)"
[ -z "$(alive)" ] || die "processes of a cell stopped by a signal are still alive: $(alive)"
# the cores: GOMAXPROCS is PRECHECK_CORES (4 by default), and a bad number is a usage error
cat >"$t/w/scripts/ci/bench-combos-measure.sh" <<'EOS'
#!/usr/bin/env bash
echo "$GOMAXPROCS $CARGO_BUILD_JOBS $RAYON_NUM_THREADS" >>"$PRECHECK_LOG"
EOS
pc -only go:arg "$t/o" || die "the cores: a run failed"
[ "$(cat "$t/log")" = "4 4 4" ] || die "the default cores are not 4: $(cat "$t/log")"
PRECHECK_CORES=2 pc -only go:arg "$t/o" || die "PRECHECK_CORES=2 failed"
[ "$(cat "$t/log")" = "2 2 2" ] || die "PRECHECK_CORES=2 was not used: $(cat "$t/log")"
rc=0; PRECHECK_CORES=0 pc -only go:arg "$t/o" 2>/dev/null || rc=$?; [ $rc -eq 2 ] || die "PRECHECK_CORES=0 did not give 2 (got $rc)"
# the lock: it is released at the end, and a second run waits for a first
[ ! -e "$t/lock" ] || die "the lock was left after a run"
cat >"$t/w/scripts/ci/bench-combos-measure.sh" <<'EOS'
#!/usr/bin/env bash
echo "start $BENCH_COMBOS_DIR" >>"$PRECHECK_LOG"; sleep 3; echo "end $BENCH_COMBOS_DIR" >>"$PRECHECK_LOG"
EOS
: >"$t/log"
(cd "$t/w" && PRECHECK_LOG="$t/log" scripts/bench/precheck.sh -only go:arg "$t/o1" 2>"$t/err1") & p1=$!
sleep 1
(cd "$t/w" && PRECHECK_LOG="$t/log" PRECHECK_LOCK_REPORT=1 scripts/bench/precheck.sh -only go:ret "$t/o2" 2>"$t/err2") & p2=$!
wait "$p1" || die "the first run failed"; wait "$p2" || die "the second run failed"
[ "$(tr '\n' ' ' <"$t/log")" = "start arg end arg start ret end ret " ] || die "two runs overlapped: $(tr '\n' ' ' <"$t/log")"
grep -q 'another precheck runs on this machine' "$t/err2" || die "the waiting run did not say it waits: $(cat "$t/err2")"
grep -q 'got the lock' "$t/err2" || die "the waiting run did not say it got the lock"
[ ! -e "$t/lock" ] || die "the lock was left after two runs"
# a lock that is renewed is waited for, up to PRECHECK_LOCK_WAIT (2); one that was not renewed for PRECHECK_LOCK_STALE is a dead run's and is taken over
mkdir "$t/lock"; echo "other pid 1" >"$t/lock/owner"; date +%s >"$t/lock/heartbeat"
rc=0; PRECHECK_LOCK_WAIT=2 pc -only go:arg "$t/o" || rc=$?; [ $rc -eq 2 ] || die "a held lock was not waited for (got $rc)"
grep -q 'gave up waiting' "$t/err" || die "the give-up was not said"
[ -d "$t/lock" ] || die "a lock of a live run was removed"
echo 1 >"$t/lock/heartbeat"
pc -only go:arg "$t/o" || die "a stale lock was not taken over: $(cat "$t/err")"
grep -q 'taken over' "$t/err" || die "the take-over was not said"
[ ! -e "$t/lock" ] || die "the lock was left after the take-over"
# a run killed without its trap (SIGKILL) leaves no writer behind: its heartbeat stops, and a second run takes the lock over once it is stale
cat >"$t/w/scripts/ci/bench-combos-measure.sh" <<'EOS'
#!/usr/bin/env bash
sleep 20
EOS
(cd "$t/w" && PRECHECK_LOG="$t/log" exec scripts/bench/precheck.sh -only go:arg "$t/o" 2>"$t/err") & pp=$!
sleep 1; [ -d "$t/lock" ] || die "the run did not take the lock"
kill -KILL "$pp"; wait "$pp" 2>/dev/null || true
sleep 2
b1=$(cat "$t/lock/heartbeat"); sleep 3; b2=$(cat "$t/lock/heartbeat")
[ "$b1" = "$b2" ] || die "the heartbeat of a killed run was still written ($b1 -> $b2)"
cat >"$t/w/scripts/ci/bench-combos-measure.sh" <<'EOS'
#!/usr/bin/env bash
echo "combos dir=$BENCH_COMBOS_DIR" >>"$PRECHECK_LOG"
EOS
PRECHECK_LOCK_STALE=2 PRECHECK_LOCK_WAIT=20 pc -only go:ret "$t/o" || die "the lock of a killed run was not taken over: $(cat "$t/err")"
grep -q 'taken over' "$t/err" || die "the take-over was not said"
echo "precheck_test: ok" >&2
