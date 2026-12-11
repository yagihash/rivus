#!/usr/bin/env bash
# Checks the `rust-verify` step of scripts/ci/test.sh with fake extractor binaries: one that says source=unknown (refused), one of another
# hash (refused), one that fails (refused), none (refused), and one that says the wanted hash (accepted). Usage: scripts/ci/test_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/test-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
want=0123456789abcdef
n=0

fake() { # fake <name> <exit code> <line>
  printf '#!/bin/sh\necho "%s"\nexit %s\n' "$3" "$2" > "$t/$1"
  chmod +x "$t/$1"
}
verify() { RIVUS_RUST_EXE="$1" RIVUS_RUST_WANT_HASH=$want scripts/ci/test.sh rust-verify >"$t/log" 2>&1; }

fake good 0 "rivus-rust 0.1.0 source=$want"
fake unknown 0 "rivus-rust 0.1.0 source=unknown"
fake other 0 "rivus-rust 0.1.0 source=fedcba9876543210"
fake broken 1 "rivus-rust 0.1.0 source=$want"

verify "$t/good" || die "a binary with the wanted hash was refused: $(cat "$t/log")"
n=$((n + 1))
for bad in unknown other broken "$t/missing"; do
  case "$bad" in /*) exe=$bad ;; *) exe=$t/$bad ;; esac
  if verify "$exe"; then die "a bad binary ($bad) passed"; fi
  case "$bad" in
    unknown | other) reason="does not say the hash of its source" ;;
    broken) reason="--rivus-version failed" ;;
    *) reason="no extractor to check" ;;
  esac
  grep -q -- "$reason" "$t/log" || die "$bad was not refused for its reason ($reason): $(cat "$t/log")"
  n=$((n + 1))
done
if verify "$t/unknown"; then die "source=unknown passed"; fi
grep -q "does not say the hash" "$t/log" || die "source=unknown was not refused for its hash: $(cat "$t/log")"
need_nonzero "rust-verify cases run" "$n"
echo "test_test: ok" >&2
