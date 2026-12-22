#!/usr/bin/env bash
# Builds the release archives in dist/ (used by release-binaries of tagpr.yml and release-build of the PR's ci.yml).
#
# Usage: scripts/build-release-archives.sh <version (without v, e.g. 1.2.3)> [<ref>]
#        scripts/build-release-archives.sh --source-only <version> [<ref>]
# <ref> is the Git ref the source tarball is made from (default HEAD; a release passes the tag v<version>).
# --source-only builds only the source tarball in dist/ (no binary build and no go-licenses; for tests).
#
# The source tarball (rivus_<version>_source.tar.gz) is used for the url and sha256 of the tap's formula. The archive/refs/tags/<tag>.tar.gz that GitHub makes by itself
# has no guarantee that its sha256 stays the same. The output of `git archive` is decided by the commit of the ref,
# and gzip -n puts no time and no file name in the header, so the same ref gives the same sha256. The top directory is rivus-<version>/.
#
# No target uses cgo (modernc.org/sqlite is pure Go). They are statically linked and cross-built together from one machine.
# Each archive holds the LICENSE of rivus and the license texts of what is linked into the binary of that target
# (MIT / BSD / Apache-2.0 ask for the license text and the notice when a binary is distributed).
#   - modules: the files that start with LICENSE, LICENCE, COPYING, NOTICE or PATENTS
#   - the Go standard library: LICENSE and PATENTS of $(go env GOROOT)
# It fails when a module has no license text (so that nothing is shipped silently without it).
set -euo pipefail

source_only=0
if [ "${1:-}" = "--source-only" ]; then
  source_only=1
  shift
fi
ver="${1:?usage: build-release-archives.sh [--source-only] <version without v> [<ref>]}"
ref="${2:-HEAD}"

# Builds the source tarball in dist/. It is built twice and the two must be identical (a difference fails).
build_source_tarball() {
  local out="dist/rivus_${ver}_source.tar.gz" again
  mkdir -p dist
  git archive --format=tar "--prefix=rivus-${ver}/" "${ref}" | gzip -n > "${out}"
  again="$(git archive --format=tar "--prefix=rivus-${ver}/" "${ref}" | gzip -n | sha256sum | cut -d' ' -f1)"
  if [ "$(sha256sum "${out}" | cut -d' ' -f1)" != "${again}" ]; then
    echo "the source tarball of ${ref} is not reproducible" >&2
    return 1
  fi
}

if [ "${source_only}" -eq 1 ]; then
  rm -rf dist
  build_source_tarball
  (cd dist && sha256sum ./*.tar.gz)
  exit 0
fi

goroot="$(go env GOROOT)"

# An official distribution has $GOROOT/LICENSE. Homebrew's Go puts LICENSE one level above libexec (= GOROOT).
go_license=""
for d in "${goroot}" "${goroot}/.."; do
  if [ -f "${d}/LICENSE" ]; then go_license="${d}/LICENSE"; break; fi
done
if [ -z "${go_license}" ]; then
  echo "no LICENSE of Go found under ${goroot}" >&2
  exit 1
fi

rm -rf build dist
mkdir -p dist

# The hash of the extractor's sources (embedded in the binary; computed in one place, internal/extractorhash). It is computed on the host, before GOOS/GOARCH of the target are set.
rust_hash="$(go run ./scripts/extractor-hash rust)"
dart_hash="$(go run ./scripts/extractor-hash dart)"

# The build stops when a dependency linked into the binary has a copyleft license (what is linked differs for each target).
# By the classification of go-licenses (the category of https://github.com/google/licenseclassifier), these are forbidden:
#   restricted: GPL, LGPL, AGPL and the like (strong copyleft)
#   reciprocal: MPL, EPL, CDDL and the like (weak copyleft; it asks for the release of the changed files)
#   forbidden:  no license, or one that restricts use (CC-BY-NC and the like)
#   unknown:    what cannot be classified (it is not known whether it is copyleft, so it does not pass). When the content is checked and there is no problem,
#               add the package to --ignore of go-licenses check (the exception stays as a diff of this file)
# go-licenses checks what builds for the GOOS/GOARCH of the target. The tool itself is installed for the host.
# renovate: datasource=go depName=github.com/google/go-licenses/v2
go_licenses_version=v2.0.1
tools="$(mktemp -d)"
trap 'rm -rf "${tools}"' EXIT
GOBIN="${tools}" go install "github.com/google/go-licenses/v2@${go_licenses_version}"

for target in linux/amd64 linux/arm64 darwin/arm64; do
  export GOOS="${target%/*}" GOARCH="${target#*/}" CGO_ENABLED=0
  name="rivus_${ver}_${GOOS}_${GOARCH}"
  work="build/${name}"
  "${tools}/go-licenses" check ./cmd/rivus --disallowed_types=forbidden,restricted,reciprocal,unknown
  mkdir -p "${work}/THIRD_PARTY_LICENSES/go"
  go build -trimpath -ldflags "-s -X main.versionStamp=${ver} -X main.rustSourceHash=${rust_hash} -X main.dartSourceHash=${dart_hash}" -o "${work}/rivus" ./cmd/rivus
  cp LICENSE "${work}/LICENSE"
  cp "${go_license}" "${work}/THIRD_PARTY_LICENSES/go/LICENSE"
  if [ -f "${goroot}/PATENTS" ]; then cp "${goroot}/PATENTS" "${work}/THIRD_PARTY_LICENSES/go/PATENTS"; fi
  # code copied into the repository keeps its own license
  vta="${work}/THIRD_PARTY_LICENSES/github.com/yagihash/rivus/internal/callgraph/vta"
  mkdir -p "${vta}"
  cp internal/callgraph/vta/LICENSE internal/callgraph/vta/PATENTS "${vta}/"
  go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/rivus | sort -u |
    while read -r mod dir; do
      dest="${work}/THIRD_PARTY_LICENSES/${mod}"
      mkdir -p "${dest}"
      found=0
      for f in "${dir}"/*; do
        case "$(basename "$f")" in
          LICENSE* | LICENCE* | COPYING* | NOTICE* | PATENTS*)
            cp "$f" "${dest}/"
            found=1
            ;;
        esac
      done
      if [ "$found" -eq 0 ]; then
        echo "no license file in ${mod}" >&2
        exit 1
      fi
    done
  tar -C build -czf "dist/${name}.tar.gz" "${name}"
done

build_source_tarball

(cd dist && sha256sum ./*.tar.gz > "rivus_${ver}_checksums.txt")
cat dist/*_checksums.txt
