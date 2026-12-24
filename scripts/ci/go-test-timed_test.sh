#!/usr/bin/env bash
# go_test_timed of lib.sh keeps the output of a test that failed, and of one that the process ended under (it has no result: the memory guard of the
# tests exits so), and not that of a test that passed. A fake `go` prints the events. Usage: scripts/ci/go-test-timed_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/go-test-timed-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
cat >"$t/go" <<'FAKE'
#!/usr/bin/env bash
ev() { printf '{"Action":"%s","Package":"p","Test":"%s","Output":"%s\\n"}\n' "$1" "$2" "$3"; }
ev run TestPassed ''; ev output TestPassed 'said by the one that passed'; ev pass TestPassed ''
ev run TestFailed ''; ev output TestFailed 'said by the one that failed'; ev fail TestFailed ''
ev run TestCutOff ''; ev output TestCutOff 'memguard: over the limit'
printf '{"Action":"fail","Package":"p","Elapsed":1}\n'
exit 1
FAKE
chmod +x "$t/go"
rc=0
out=$(PATH="$t:$PATH"; go_test_timed ./... 2>&1) || rc=$?
[ "$rc" = 1 ] || die "the exit status of go test was not kept: $rc"
for want in 'said by the one that failed' 'memguard: over the limit' 'output of the failed test p TestCutOff'; do
  case "$out" in *"$want"*) ;; *) die "not in the log: $want: $out" ;; esac
done
case "$out" in *'said by the one that passed'*) die "the output of a passed test is in the log: $out" ;; esac
echo ok
