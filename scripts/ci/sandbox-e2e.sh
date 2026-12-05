#!/usr/bin/env bash
# The jobs sandbox-e2e-linux and sandbox-e2e-darwin. Usage: scripts/ci/sandbox-e2e.sh <install|build|run>
#   install  the pinned nightly of Rust
#   build    build rivus and the Rust extractor (`rivus setup rust`)
#   run      read a hostile crate under the sandbox (scripts/sandbox-e2e.sh, the check itself)
source "$(dirname "$0")/lib.sh"

case "${1:?usage: sandbox-e2e.sh <install|build|run>}" in
  install)
    (cd extractor/rust && rustup toolchain install) ;;
  build)
    go build -o "$TMP_DIR/rivus" ./cmd/rivus
    RIVUS_RUST_DATA_DIR="$TMP_DIR/rivus-data" "$TMP_DIR/rivus" setup rust -source extractor/rust -y
    [ -x "$TMP_DIR/rivus" ] && [ -d "$TMP_DIR/rivus-data" ] || die "rivus or the extractor was not built" ;;
  run)
    RIVUS_RUST_DATA_DIR="$TMP_DIR/rivus-data" scripts/sandbox-e2e.sh "$TMP_DIR/rivus" ;;
  *) die "unknown step '$1'" ;;
esac
