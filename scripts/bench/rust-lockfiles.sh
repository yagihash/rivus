#!/usr/bin/env bash
# Makes the Cargo.lock of every Rust fixture of rivus-bench before it is measured. The lockfile is not in git: the first cargo makes it, and on a cold
# checkout that happened while rivus was reading the fixture ("Cargo.lock changed while it was being read"). Run by flow.sh and calls.sh.
# Usage: scripts/bench/rust-lockfiles.sh <rivus-bench checkout>
# Runs `cargo generate-lockfile --offline` in every fixtures/rust/*/ that has a Cargo.toml (no download). Fails when there is no such fixture, when
# cargo is missing or when one run fails; it never goes on silently.
set -euo pipefail
bench=${1:?usage: rust-lockfiles.sh <rivus-bench checkout>}
command -v cargo >/dev/null 2>&1 || { echo "error: rust-lockfiles: cargo is not on PATH" >&2; exit 1; }
n=0
for manifest in "$bench"/fixtures/rust/*/Cargo.toml; do
  [ -e "$manifest" ] || continue
  dir=$(dirname "$manifest")
  cargo generate-lockfile --offline --manifest-path "$manifest" >&2 \
    || { echo "error: rust-lockfiles: cargo generate-lockfile --offline failed in $dir" >&2; exit 1; }
  [ -e "$dir/Cargo.lock" ] || { echo "error: rust-lockfiles: no Cargo.lock in $dir after generate-lockfile" >&2; exit 1; }
  n=$((n + 1))
done
[ "$n" -gt 0 ] || { echo "error: rust-lockfiles: no Cargo.toml under $bench/fixtures/rust/*/" >&2; exit 1; }
echo "rust-lockfiles: $n Cargo.lock ready" >&2
