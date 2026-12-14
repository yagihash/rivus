#!/usr/bin/env bash
# Checks scripts/ci/bench-langs.sh (which languages' bench a pull request runs). Usage: scripts/ci/bench-langs-select_test.sh
source "$(dirname "$0")/lib.sh"
langs() { printf '%s\n' "$@" | scripts/ci/bench-langs.sh | sed -n 's/^bench_langs=//p'; }
want() { # <json> <paths...>
  local w=$1 got
  shift
  got=$(langs "$@")
  [ "$got" = "$w" ] || die "$*: got $got, want $w"
}
want '["go"]' scripts/bench/baselines/flow/go.json
want '["dart"]' extractor/dart/lib/a.dart
want '["dart"]' testdata/zoo-dart/a.dart scripts/bench/baselines/combos/dart-ret.json
want '["rust"]' extractor/rust/src/main.rs
want '["go","rust"]' scripts/bench/baselines/flow/go.json extractor/rust/a.rs
# tests and the fixtures that no bench reads: no bench
want '[]' internal/taint/a_test.go cmd/rivus/main_test.go scripts/ci/x_test.go
want '[]' testdata/go-curated/a.go testdata/zoo-go-pkg/x/y.go testdata/go/cases/a.go testdata/rust-flow/src/lib.rs testdata/zoo-rust-app/a.rs testdata/zoo-dart/a.dart
want '[]' testdata/ir/a.json testdata/zoo/a testdata/scc/a.go testdata/examples/rules/a.yaml testdata/dogfood/rules.yaml testdata/gcp/a.go
want '["dart"]' testdata/go/a.go extractor/dart/a.dart
# the tests of the measuring, a test with a non-test file, and a testdata directory that is not known: every language
want '["go","dart","rust"]' scripts/benchcmp/a_test.go scripts/scalecmp/a_test.go
want '["go","dart","rust"]' internal/a_test.go internal/a.go
want '["go","dart","rust"]' testdata/new-dir/a.go
want '["go","dart","rust"]' internal/a/b.go
want '["go","dart","rust"]' extractor/dart/lib/a.dart internal/a/b.go
want '["go","dart","rust"]' scripts/bench/loosen.json
want '["go","dart","rust"]' .github/workflows/ci.yml
want '["go","dart","rust"]' pkg/a.go
want '["go","dart","rust"]' .github/workflows/pages.yml
want '[]' .github/workflows/tagpr.yml renovate.json CHANGELOG.md skills/x/SKILL.md
want '[]' README.md
want '[]' README.md extractor/dart/README.md
# nothing could be read: every language
[ "$(scripts/ci/bench-langs.sh </dev/null | sed -n 's/^bench_langs=//p')" = '["go","dart","rust"]' ] || die "an empty list did not run every language"
[ "$(scripts/ci/bench-langs.sh --all </dev/null | sed -n 's/^bench_langs=//p')" = '["go","dart","rust"]' ] || die "--all did not run every language"
# the combos: the directions of combo-dirs.sh for the selected languages only
c=$(printf 'extractor/dart/a.dart\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_combos=//p')
[ "$c" = '[{"lang":"dart","dir":"arg"},{"lang":"dart","dir":"ret"},{"lang":"dart","dir":"xmod"},{"lang":"dart","dir":"async"},{"lang":"dart","dir":"dyn"},{"lang":"dart","dir":"nest"}]' ] || die "combos: $c"
[ "$(printf 'README.md\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_combos=//p')" = '[]' ] || die "combos of no language"
echo "bench-langs-select_test: ok" >&2
