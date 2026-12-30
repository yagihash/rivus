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
      extractor/dart/test/versions/a extractor/dart/test/versions/b testdata/dart-curated testdata/dart/cases/pbrecv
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
    # Nothing readable (no run, an expired artifact) is "no base": the ratio is not judged, the limits per function are.
    stats=${RIVUS_SELF_STATS_OUT:?RIVUS_SELF_STATS_OUT}
    [ -f "$stats" ] || { echo "no self-analysis numbers in this shard: it ran in another one"; exit 0; }
    bdir=$TMP_DIR/self-analysis-base
    rm -rf "$bdir"
    # BASE_SHA is the base branch's commit the pull request is checked against (the event's base.sha). It can differ from what the merge commit that was checked out is made on
    # (its first parent): main moved after the event. The checkout is one commit deep, so the first parent is fetched (a public repository: no credentials needed); the one the CI really
    # used wins, and both are in the log when they differ.
    sha=${BASE_SHA:-}
    git fetch --quiet --depth=2 origin "$(git rev-parse HEAD)" >/dev/null 2>&1 || true
    parent=$(git rev-parse --verify --quiet HEAD^1 2>/dev/null || true)
    if [ -n "$parent" ] && [ -n "$sha" ] && [ "$parent" != "$sha" ]; then
      echo "base mismatch: base.sha of the event is $sha, the first parent of the merge commit is $parent (the first parent is used)"
    fi
    sha=${parent:-$sha}
    echo "base commit: ${sha:-unknown}"
    # The main run of the base commit may be still running or failed: its artifact is not there. The base is then the latest successful main run before the base commit
    # (never waited for), and the log and the report say whose numbers they are.
    note=
    got=
    try_run() { [ -n "$1" ] && rm -rf "$bdir" && gh run download "$1" --name self-analysis --dir "$bdir" >/dev/null 2>&1; }
    run=
    [ -z "$sha" ] || run=$(gh run list --workflow ci.yml --branch main --commit "$sha" --status success --limit 1 --json databaseId --jq '.[0].databaseId // empty' 2>/dev/null || true)
    if try_run "$run"; then
      got=1
      echo "base: run $run of main ($sha)"
    elif [ -n "$sha" ]; then
      date=$(gh api "repos/${GH_REPO:-}/commits/$sha" --jq '.commit.committer.date' 2>/dev/null || true)
      cands=
      [ -z "$date" ] || cands=$(gh run list --workflow ci.yml --branch main --event push --status success --created "<=$date" --limit 10 --json databaseId,headSha --jq '.[] | "\(.databaseId) \(.headSha)"' 2>/dev/null || true)
      while read -r rid rsha; do
        [ -n "$rid" ] || continue
        [ "$rsha" != "$sha" ] || continue
        if try_run "$rid"; then
          got=1
          note="the main run of the base commit $sha has no artifact (still running, failed, or cancelled by a newer push): compared with the values of the last successful main run before it, $rid (commit $rsha)."
          export SELF_BASE_SHA=$rsha
          SELF_BASE_AHEAD=$(gh api "repos/${GH_REPO:-}/compare/$rsha...$sha" --jq '.ahead_by' 2>/dev/null || true)
          # gh api prints the error body on stdout for an HTTP error: only a number is a count
          [[ $SELF_BASE_AHEAD =~ ^[0-9]+$ ]] || SELF_BASE_AHEAD=
          export SELF_BASE_AHEAD
          echo "base: no usable run for $sha; the numbers of the previous successful main run $rid ($rsha)"
          break
        fi
      done <<<"$cands"
    fi
    [ -n "$got" ] || echo "base: none (no main run with the artifact for ${sha:-?}, nor before it)"
    export SELF_BASE_NOTE=$note
    scripts/ci/self-check.sh "$stats" "$bdir/self-analysis.json" ;;
  *) die "unknown step '$1'" ;;
esac
