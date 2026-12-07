#!/usr/bin/env bash
# Checks scripts/bench/rust-lockfiles.sh on fake fixtures: with a fake `cargo` (always), and with the real one (skipped, and said so, when cargo is missing).
# Usage: scripts/bench/rust-lockfiles_test.sh
source "$(dirname "$0")/../ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/rust-lockfiles-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
S=scripts/bench/rust-lockfiles.sh
mkdir -p "$t/bin" "$t/b/fixtures/rust/a" "$t/b/fixtures/rust/b" "$t/b/fixtures/rust/notcrate"
for f in a b; do printf '[package]\nname = "%s"\nversion = "0.1.0"\n' "$f" > "$t/b/fixtures/rust/$f/Cargo.toml"; done
# fake cargo: writes Cargo.lock next to --manifest-path, fails when FAKE_FAIL names the crate's directory.
cat > "$t/bin/cargo" <<'CARGO'
#!/usr/bin/env bash
[ "$1 $2" = "generate-lockfile --offline" ] || { echo "fake cargo: unexpected args: $*" >&2; exit 2; }
m=$4; d=$(dirname "$m")
[ "$(basename "$d")" != "${FAKE_FAIL:-}" ] || { echo "fake cargo: failed" >&2; exit 101; }
echo lock > "$d/Cargo.lock"
CARGO
chmod +x "$t/bin/cargo"
PATH="$t/bin:$PATH" bash "$S" "$t/b" 2>/dev/null || die "fake cargo: the script failed"
[ -e "$t/b/fixtures/rust/a/Cargo.lock" ] && [ -e "$t/b/fixtures/rust/b/Cargo.lock" ] || die "Cargo.lock was not made for every fixture"
[ ! -e "$t/b/fixtures/rust/notcrate/Cargo.lock" ] || die "a directory without Cargo.toml got a Cargo.lock"
rm "$t/b/fixtures/rust/a/Cargo.lock" "$t/b/fixtures/rust/b/Cargo.lock"
! PATH="$t/bin:$PATH" FAKE_FAIL=b bash "$S" "$t/b" >/dev/null 2>&1 || die "a failed cargo did not fail the script"
mkdir -p "$t/empty/fixtures/rust"
! PATH="$t/bin:$PATH" bash "$S" "$t/empty" >/dev/null 2>&1 || die "no fixture did not fail the script"
# no cargo on PATH: must fail (bash and coreutils are found by absolute path).
! PATH="/nonexistent" /bin/bash "$S" "$t/b" >/dev/null 2>&1 || die "a missing cargo did not fail the script"
# the real cargo, when there is one.
if command -v cargo >/dev/null 2>&1; then
  mkdir -p "$t/r/fixtures/rust/x/src"; printf '[package]\nname = "x"\nversion = "0.1.0"\nedition = "2021"\n' > "$t/r/fixtures/rust/x/Cargo.toml"; : > "$t/r/fixtures/rust/x/src/lib.rs"
  bash "$S" "$t/r" 2>/dev/null || die "real cargo: the script failed"
  [ -e "$t/r/fixtures/rust/x/Cargo.lock" ] || die "real cargo: no Cargo.lock"
else
  echo "rust-lockfiles_test: SKIPPED the real-cargo case (cargo is not on PATH)" >&2
fi
echo "rust-lockfiles_test: ok" >&2
