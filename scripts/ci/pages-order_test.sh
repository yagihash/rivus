#!/usr/bin/env bash
# Checks scripts/ci/pages-order.sh with a fake `gh`. Usage: scripts/ci/pages-order_test.sh
source "$(dirname "$0")/lib.sh"
check() { [ "$2" = "$3" ] || die "$1: got '$2', want '$3'"; }
t=$(mktemp -d "$TMP_DIR/pages-order-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
cat >"$t/bin/gh" <<'SH'
#!/usr/bin/env bash
[ "${FAKE_GH_STATUS:-}" != fail ] || exit 1
echo "$FAKE_GH_STATUS"
SH
chmod +x "$t/bin/gh"
run() { FAKE_GH_STATUS=$1 PATH="$t/bin:$PATH" GITHUB_REPOSITORY=o/r scripts/ci/pages-order.sh aaa bbb 2>"$t/err"; }
check "ahead" "$(run ahead)" skip
check "behind" "$(run behind)" publish
check "identical" "$(run identical)" publish
check "diverged" "$(run diverged)" publish
check "api failed" "$(run fail)" skip
grep -q '^::warning::' "$t/err" || die "a failed compare gave no warning"
check "empty answer" "$(run '')" skip
echo "pages-order_test: ok" >&2
