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
# a package of one language only
want '["go"]' internal/frontend/gossa/load.go internal/frontend/goir/ops.go internal/frontend/accept/diff.go internal/callgraph/callgraph.go internal/ssabuild/a.go internal/ssacheck/a.go
want '["go"]' internal/model/builtin/go-stdlib.yaml internal/model/builtin/go-pure.dead-allow
want '["dart"]' internal/model/builtin/dart-core.yaml internal/model/builtin/dart-dio.dead-allow
want '["rust"]' internal/model/builtin/rust-core.yaml
want '["go","dart"]' internal/frontend/gossa/load.go internal/model/builtin/dart-core.yaml
# a test file in them runs no bench; a package or file that is not named runs every language
want '[]' internal/frontend/gossa/load_test.go internal/callgraph/a_test.go
want '["go","dart","rust"]' internal/frontend/newlang/a.go internal/frontend/a.go internal/irssa/a.go internal/model/builtin/builtin.go internal/model/builtin/other.yaml internal/taint/a.go cmd/rivus/main.go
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
# bench_flow_default: false in a pull request unless it changes that measurement; always true for --all and for an empty list
fd() { printf '%s\n' "$@" | scripts/ci/bench-langs.sh | sed -n 's/^bench_flow_default=//p'; }
[ "$(fd README.md)" = false ] || die "README.md ran the default flags"
[ "$(fd .github/workflows/ci.yml scripts/ci/bench-langs.sh)" = false ] || die "ci.yml ran the default flags"
for p in scripts/bench/baselines/flow-default/go.json scripts/bench/baselines/combos/go.json scripts/ci/bench-flow-default.sh scripts/benchcmp/run.go scripts/bench/flow.sh scripts/bench/fetch.sh make/30-bench.mk; do
  [ "$(fd README.md "$p")" = true ] || die "$p did not run the default flags"
done
[ "$(scripts/ci/bench-langs.sh --all </dev/null | sed -n 's/^bench_flow_default=//p')" = true ] || die "--all did not run the default flags"
[ "$(scripts/ci/bench-langs.sh </dev/null | sed -n 's/^bench_flow_default=//p')" = true ] || die "an empty list did not run the default flags"
echo "bench-langs-select_test: ok" >&2
