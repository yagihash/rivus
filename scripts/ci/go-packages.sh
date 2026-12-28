#!/usr/bin/env bash
# The job go-packages. Usage: scripts/ci/go-packages.sh <step>
#   warm | vet | staticcheck | vet-darwin | vet-archs | shard-check | test-with-scripts [guards]
# Environment: SHORT ("-short" or empty).
source "$(dirname "$0")/lib.sh"

# vet_pkgs <packages...> (GOOS, GOARCH, CGO_ENABLED from the environment): go vet, and fail if the packages are none.
vet_pkgs() {
  need_nonzero "packages to vet" "$(go list "$@" | wc -l | tr -d ' ')"
  go vet "$@"
}

# test_pkgs: the tests of every package but cmd/rivus (cmd/rivus is tested in the shards of the job `test`).
test_pkgs() {
  local pkgs
  mapfile -t pkgs < <(go list ./... | grep -v '/cmd/rivus$')
  need_nonzero "packages to test" "${#pkgs[@]}"
  go_test_timed ${SHORT:+"$SHORT"} -timeout 30m "${pkgs[@]}"
}

# test_with_scripts [guards]: test_pkgs and scripts/ci/script-tests.sh at the same time (the two are about equally long and share nothing: the Go tests
# use t.TempDir and ports of 127.0.0.1:0, the script tests use their own mktemp directories and temporary repositories, and neither writes in the work tree).
# Each one's output goes to its own file and is printed whole when both ended, so lines never mix, and the step fails when either failed (both exit
# codes are read, the first failure does not hide the second).
test_with_scripts() {
  local d rc_go=0 rc_sc=0 pid_go pid_sc
  d=$(mktemp -d "$TMP_DIR/go-packages-tests.XXXXXX")
  (test_pkgs >"$d/go.log" 2>&1) &
  pid_go=$!
  (scripts/ci/script-tests.sh ${1:+"$1"} >"$d/scripts.log" 2>&1) &
  pid_sc=$!
  wait "$pid_go" || rc_go=$?
  wait "$pid_sc" || rc_sc=$?
  echo "::group::Tests of the packages other than cmd/rivus (exit $rc_go)" >&2
  cat "$d/go.log"
  echo "::endgroup::" >&2
  # script-tests.sh opens a group for each test: no outer group, which would nest them
  echo "Tests of the scripts of scripts/ci (exit $rc_sc):" >&2
  cat "$d/scripts.log"
  rm -rf "$d"
  [ "$rc_go" -eq 0 ] || log "FAILED: the tests of the packages (exit $rc_go)"
  [ "$rc_sc" -eq 0 ] || log "FAILED: the tests of the scripts (exit $rc_sc)"
  [ "$rc_go" -eq 0 ] && [ "$rc_sc" -eq 0 ] || exit 1
}

case "${1:?usage: go-packages.sh <warm|vet|staticcheck|vet-darwin|vet-archs|shard-check|test-with-scripts>}" in
  warm) make go-warm ;;
  vet) vet_pkgs ./... ;;
  staticcheck)
    # The version is pinned (a new one adds checks, which would fail a pull request that did not change anything). Exceptions are `//lint:ignore <check> <reason>`
    # next to the code.
    go install honnef.co/go/tools/cmd/staticcheck@2026.2.2
    need_nonzero "packages to check" "$(go list ./... | wc -l | tr -d ' ')"
    "$(go env GOPATH)/bin/staticcheck" ./... ;;
  vet-darwin) GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 vet_pkgs ./cmd/rivus ./internal/sandbox ;;
  vet-archs)
    # the sandbox for the architectures that have no filter
    export CGO_ENABLED=0
    for arch in 386 arm riscv64 ppc64le s390x loong64 mips64le; do
      echo "== $arch"
      GOARCH=$arch vet_pkgs ./internal/sandbox
    done ;;
  shard-check) make shard-check N=4 && make shard-check N=5 && RIVUS_SELF_ANALYSIS=1 make shard-check N=4 ;; # the two shard counts of the job `test`, and the pins of a run with the self-analysis
  test-with-scripts) test_with_scripts "${2:-}" ;;
  *) die "unknown step '$1'" ;;
esac
