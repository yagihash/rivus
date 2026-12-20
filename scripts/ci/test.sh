#!/usr/bin/env bash
# The job test (one shard of the matrix). Usage: scripts/ci/test.sh <step>
#   dart-gen | dart-pub-get | rust-install | rust-hash | rust-build | dart-analyze | dart-test | dart-zoo-analyze
#   rust-verify | rust-test | rust-zoo-build | rust-zoo-test | warm | shard | self-check
# Environment of `shard`: SHORT, SHARD_INDEX, SHARD_TOTAL, RIVUS_DART, RIVUS_REQUIRE_DART, RIVUS_RUST, RIVUS_REQUIRE_RUST,
# RIVUS_REQUIRE_EXTRACTOR_HASH, RIVUS_REQUIRE_GCP, RIVUS_DOGFOOD, RIVUS_DART_EXE_DIR (they are passed by the workflow).
source "$(dirname "$0")/lib.sh"

# sum_of <file> <what> <sed -n expression that prints one number per matching line>: the sum of the numbers must be > 0.
sum_of() {
  local file=$1 what=$2 expr=$3 total
  total=$(sed -nE "$expr" "$file" | awk '{ s += $1 } END { print s + 0 }')
  need_nonzero "$what" "$total"
}

# pub_get <flag> <dir...>: `dart pub get <flag>` in each directory that has a pubspec.yaml (one without is skipped); fail if there was none.
# pub_get_all <dir...>: the same, but every directory must have a pubspec.yaml.
pub_get() {
  local n=0 flag=$1
  shift
  for d in "$@"; do
    if [ -f "$d/pubspec.yaml" ]; then
      (cd "$d" && dart pub get ${flag:+"$flag"})
      n=$((n + 1))
    fi
  done
  need_nonzero "packages resolved" "$n"
}

pub_get_all() {
  local d
  for d in "$@"; do
    [ -f "$d/pubspec.yaml" ] || die "no pubspec.yaml in $d"
  done
  pub_get "" "$@"
}

# rust_verify: the built extractor says the hash of the source that the cache key holds. A binary without it (source=unknown) or of
# another source must never be kept: the cache is keyed by that hash and every later run would restore it.
# RIVUS_RUST_EXE and RIVUS_RUST_WANT_HASH replace the binary and the hash, so that test_test.sh can use a fake binary.
rust_verify() {
  local want line exe=${RIVUS_RUST_EXE:-extractor/rust/target/debug/rivus-rust}
  want="${RIVUS_RUST_WANT_HASH:-$(go run ./scripts/extractor-hash rust)}"
  [ -x "$exe" ] || die "no extractor to check: $exe"
  line="$("$exe" --rivus-version)" || die "rivus-rust --rivus-version failed"
  case "$line" in
    *" source=$want") echo "the extractor says its source hash: $line" ;;
    *) die "the built extractor does not say the hash of its source: got '$line', want source=$want" ;;
  esac
}

out=$(mktemp "$TMP_DIR/test.XXXXXX")
trap 'rm -f "$out"' EXIT

case "${1:?usage: test.sh <step>}" in
  dart-gen) make zoo-dart-gen ;;
  dart-pub-get)
    pub_get --enforce-lockfile extractor/dart extractor/dart/test/sample extractor/dart/test/monorepo/app extractor/dart/test/monorepo/shared \
      extractor/dart/test/versions/a extractor/dart/test/versions/b testdata/dart-curated
    pub_get_all testdata/zoo-dart/cells testdata/zoo-dart/exec ;;
  rust-install)
    (cd extractor/rust && rustup toolchain install) ;;
  rust-hash)
    echo "hash=$(go run ./scripts/extractor-hash rust)" >> "${GITHUB_OUTPUT:-/dev/stdout}" ;;
  rust-build)
    RIVUS_EXTRACTOR_SRC_HASH="$(go run ./scripts/extractor-hash rust)"
    export RIVUS_EXTRACTOR_SRC_HASH
    # the build script reads the hash: make it run again whatever a restored target holds
    # a failed clean is logged, not fatal: the build goes on, but the log says that the build script may not have run again
    (cd extractor/rust && { cargo clean -p rivus || echo "warning: cargo clean -p rivus failed; the build script may not run again with the new hash" >&2; } && cargo build --locked)
    [ -x extractor/rust/target/debug/rivus-rust ] || die "the Rust extractor was not built: extractor/rust/target/debug/rivus-rust"
    rust_verify
    echo "built: extractor/rust/target/debug/rivus-rust" ;;
  rust-verify)
    rust_verify ;;
  dart-analyze)
    (cd extractor/dart && dart analyze lib bin) ;;
  dart-test)
    (cd extractor/dart && dart test) 2>&1 | tee "$out"
    # "00:12 +345 ~2: All tests passed!" (a terminal) or "🎉 345 tests passed." (a log)
    need_nonzero "Dart tests that passed" "$(sed -nE 's/.*\+([0-9]+)( [~-][0-9]+)*: All tests passed.*/\1/p; s/.*🎉 ([0-9]+) tests? passed.*/\1/p' "$out" | tail -n 1)" ;;
  dart-zoo-analyze)
    # the same check as pub_get_all: a package without pubspec.yaml is an error, not a skip
    n=0
    for d in testdata/zoo-dart/cells testdata/zoo-dart/exec; do
      [ -f "$d/pubspec.yaml" ] || die "no pubspec.yaml in $d"
      (cd "$d" && dart analyze)
      n=$((n + 1))
    done
    need_nonzero "packages analyzed" "$n" ;;
  rust-test)
    (cd extractor/rust && cargo test --locked) 2>&1 | tee "$out"
    sum_of "$out" "Rust tests that passed" 's/^test result: ok\. ([0-9]+) passed.*/\1/p' ;;
  rust-zoo-build)
    (cd testdata/zoo-rust && cargo build --locked --offline)
    [ -d testdata/zoo-rust/target ] || die "the Rust zoo left no target directory" ;;
  rust-zoo-test)
    (cd testdata/zoo-rust/exec && cargo test --locked --offline) 2>&1 | tee "$out"
    sum_of "$out" "Rust zoo tests that passed" 's/^test result: ok\. ([0-9]+) passed.*/\1/p' ;;
  warm) make go-warm ;;
  shard)
    : "${SHARD_INDEX:?SHARD_INDEX}" "${SHARD_TOTAL:?SHARD_TOTAL}"
    # make test-shard stops when the shard has no test; here the packages that ran are counted too
    # -v for the time of each test: the slowest are printed below, which is what the pins of scripts/shard.sh are moved by
    GOFLAGS="${GOFLAGS:+$GOFLAGS }-v" make test-shard I="$SHARD_INDEX" N="$SHARD_TOTAL" 2>&1 | tee "$out"
    grep -qE '^ok[[:space:]].*cmd/rivus[[:space:]]' "$out" || die "cmd/rivus did not report ok"
    grep -q 'no tests to run' "$out" && die "cmd/rivus ran no test"
    echo "the slowest tests of shard $SHARD_INDEX/$SHARD_TOTAL (seconds, name):"
    { grep -E '^--- (PASS|FAIL): ' "$out" | sed -E 's/^--- (PASS|FAIL): ([^ ]+) \(([0-9.]+)s\).*/\3 \2/' | sort -rn | awk 'NR <= 25'; } || true
    echo "shard $SHARD_INDEX/$SHARD_TOTAL passed" ;;
  self-check)
    # The pull request's self-analysis against its base's: the base is the artifact `self-analysis` of the main run of the base commit of the pull request (BASE_SHA).
    # Nothing readable (no run, an expired artifact) is "no base": the ratio is not judged, the limit is.
    stats=${RIVUS_SELF_STATS_OUT:?RIVUS_SELF_STATS_OUT}
    [ -f "$stats" ] || { echo "no self-analysis numbers in this shard: it ran in another one"; exit 0; }
    bdir=$TMP_DIR/self-analysis-base
    rm -rf "$bdir"
    # BASE_SHA is the base branch's commit the pull request is checked against (the event's base.sha): the checkout is one commit deep, so HEAD^1 does not exist
    sha=${BASE_SHA:-$(git rev-parse HEAD^1 2>/dev/null || true)}
    echo "base commit: ${sha:-unknown}"
    run=
    [ -z "$sha" ] || run=$(gh run list --workflow ci.yml --branch main --commit "$sha" --status success --limit 1 --json databaseId --jq '.[0].databaseId // empty' 2>/dev/null || true)
    if [ -n "$run" ] && gh run download "$run" --name self-analysis --dir "$bdir" >/dev/null 2>&1; then
      echo "base: run $run of main ($sha)"
    else
      echo "base: none (no main run with the artifact for ${sha:-?})"
    fi
    scripts/ci/self-check.sh "$stats" "$bdir/self-analysis.json" ;;
  *) die "unknown step '$1'" ;;
esac
