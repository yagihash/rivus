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
want '["go"]' testdata/go-curated/a.go
want '["go"]' testdata/zoo-go-pkg/x/y.go scripts/bench/baselines/flow/go.json
want '["dart"]' extractor/dart/lib/a.dart
want '["dart"]' testdata/zoo-dart/a.dart scripts/bench/baselines/combos/dart-ret.json
want '["rust"]' testdata/rust-flow/src/lib.rs
want '["rust"]' testdata/zoo-rust-app/a.rs extractor/rust/src/main.rs
want '["go","rust"]' testdata/go/a.go testdata/rust-flow/a.rs
want '["go","dart","rust"]' internal/a/b.go
want '["go","dart","rust"]' extractor/dart/lib/a.dart internal/a/b.go
want '["go","dart","rust"]' testdata/ir/a.json
want '["go","dart","rust"]' testdata/zoo/a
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
