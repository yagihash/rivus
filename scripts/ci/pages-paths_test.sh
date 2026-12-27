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
no skills/rivus-usage/SKILL.md
yes extractor/dart/lib/README.md
yes extractor/rust/src/README.md
no extractor/dart/README.md extractor/go/README.md
# a list longer than a pipe (64KB) whose first line already matches: the writer must not die of SIGPIPE under pipefail
filler() { local i; for i in $(seq 1 6000); do echo "docs/generated/some/long/path/number-$i.md"; done; }
[ "$(filler | wc -c)" -gt 100000 ] || die "the list is too short to fill a pipe"
set -o pipefail
{ echo go.mod; filler; } | scripts/ci/pages-paths.sh 2>/dev/null || die "a long list (first line matches) not published"
# the match is at the end of a long list
{ filler; echo internal/x.go; } | scripts/ci/pages-paths.sh 2>/dev/null || die "a long list (last line matches) not published"
filler | scripts/ci/pages-paths.sh 2>/dev/null && die "a long list with no match published"
! scripts/ci/pages-paths.sh </dev/null 2>/dev/null || die "an empty list published"
echo "pages-paths_test: ok" >&2
