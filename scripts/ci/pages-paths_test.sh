#!/usr/bin/env bash
# Checks scripts/ci/pages-paths.sh. Usage: scripts/ci/pages-paths_test.sh
source "$(dirname "$0")/lib.sh"
yes() { printf '%s\n' "$@" | scripts/ci/pages-paths.sh 2>/dev/null || die "not published: $*"; }
no() { ! printf '%s\n' "$@" | scripts/ci/pages-paths.sh 2>/dev/null || die "published: $*"; }
yes internal/a/b.go
yes README.md go.mod
yes CHANGELOG.md scripts/ci/pages-merge.sh
yes extractor/dart/lib/x.dart
yes extractor/rust/README.md extractor/rust/src/main.rs
yes .github/workflows/pages.yml
yes testdata/x/y.go Makefile
no README.md
no CHANGELOG.md renovate.json LICENSE
no extractor/rust/README.md
no .github/workflows/ci.yml .github/workflows/tagpr.yml
no docs/adr/001.md
! scripts/ci/pages-paths.sh </dev/null 2>/dev/null || die "an empty list published"
echo "pages-paths_test: ok" >&2
