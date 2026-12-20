#!/usr/bin/env bash
# The job go-packages. Usage: scripts/ci/go-packages.sh <step>
#   warm | vet | staticcheck | vet-darwin | vet-archs | test | shard-check
# Environment: SHORT ("-short" or empty).
source "$(dirname "$0")/lib.sh"

# vet_pkgs <packages...> (GOOS, GOARCH, CGO_ENABLED from the environment): go vet, and fail if the packages are none.
vet_pkgs() {
  need_nonzero "packages to vet" "$(go list "$@" | wc -l | tr -d ' ')"
  go vet "$@"
}

case "${1:?usage: go-packages.sh <warm|vet|staticcheck|vet-darwin|vet-archs|test|shard-check>}" in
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
  test)
    # cmd/rivus is tested in the shards of the job `test`
    mapfile -t pkgs < <(go list ./... | grep -v '/cmd/rivus$')
    need_nonzero "packages to test" "${#pkgs[@]}"
    go_test_timed ${SHORT:+"$SHORT"} -timeout 30m "${pkgs[@]}" ;;
  shard-check) make shard-check N=3 && make shard-check N=5 ;; # the two shard counts of the job `test`
  *) die "unknown step '$1'" ;;
esac
