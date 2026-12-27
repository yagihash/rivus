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
want '["go"]' internal/frontend/gossa/load.go internal/frontend/goir/ops.go internal/frontend/accept/diff.go internal/callgraph/callgraph.go internal/ssacheck/a.go
want '["go"]' internal/model/builtin/models/go-stdlib.yaml internal/model/builtin/models/go-pure.dead-allow
want '["dart"]' internal/model/builtin/models/dart-core.yaml internal/model/builtin/models/dart-dio.dead-allow
want '["rust"]' internal/model/builtin/models/rust-core.yaml
want '["go"]' internal/model/builtin/models/go-stdlib.yaml internal/packs/models/go-gin.yaml
want '["dart"]' internal/model/builtin/models/dart-core.yaml internal/packs/models/dart-dio.yaml
want '["rust"]' internal/model/builtin/models/rust-std.yaml internal/packs/models/rust-web.yaml
want '["go","dart","rust"]' internal/model/builtin/rules/default-rules.yaml
want '["go","dart"]' internal/frontend/gossa/load.go internal/model/builtin/models/dart-core.yaml
# a test file in them runs no bench; a package or file that is not named runs every language
want '[]' internal/frontend/gossa/load_test.go internal/callgraph/a_test.go
want '["go","dart","rust"]' internal/frontend/newlang/a.go internal/frontend/a.go internal/irssa/a.go internal/ssabuild/a.go internal/model/builtin/builtin.go internal/model/builtin/other.yaml internal/taint/a.go cmd/rivus/main.go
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
# the combos: the groups of directions of combo-dirs.sh for the selected languages only
c=$(printf 'scripts/bench/baselines/flow/dart.json\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_groups=//p')
[ "$c" = '[{"lang":"dart","flow":true,"small":true,"std":true,"dirs":""}]' ] || die "groups: $c"
c=$(printf 'scripts/bench/baselines/flow/dart.json\nscripts/ci/combo-dirs.sh\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_groups=//p')
case "$c" in *'"dirs":""},{"lang":"dart","flow":false,"small":false,"std":false,"dirs":"arg ret nest dyn xmod async try"}'*) ;; *) die "groups with combos: $c" ;; esac
[ "$(printf 'README.md\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_groups=//p')" = '[]' ] || die "groups of no language"
# bench_flow_default: false in a pull request unless it changes that measurement; always true for --all and for an empty list
fd() { printf '%s\n' "$@" | scripts/ci/bench-langs.sh | sed -n 's/^bench_flow_default=//p'; }
[ "$(fd README.md)" = false ] || die "README.md ran the default flags"
[ "$(fd .github/workflows/ci.yml scripts/ci/bench-langs.sh)" = false ] || die "ci.yml ran the default flags"
for p in scripts/bench/baselines/flow-default/go.json scripts/bench/baselines/combos/go.json scripts/ci/bench-flow-default.sh scripts/benchcmp/run.go scripts/bench/flow.sh scripts/bench/fetch.sh make/30-bench.mk; do
  [ "$(fd README.md "$p")" = true ] || die "$p did not run the default flags"
done
# doc.go and *_test.go of benchcmp are not an exception; they still run every language
[ "$(fd scripts/benchcmp/doc.go)" = false ] || die "benchcmp/doc.go ran the default flags"
[ "$(fd scripts/benchcmp/run_test.go scripts/benchcmp/doc.go)" = false ] || die "benchcmp/*_test.go ran the default flags"
[ "$(fd scripts/benchcmp/doc.go scripts/benchcmp/run.go)" = true ] || die "benchcmp/run.go with doc.go did not run the default flags"
[ "$(printf 'scripts/benchcmp/doc.go\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_langs=//p')" = '["go","dart","rust"]' ] || die "benchcmp/doc.go did not run every language"
[ "$(scripts/ci/bench-langs.sh --all </dev/null | sed -n 's/^bench_flow_default=//p')" = true ] || die "--all did not run the default flags"
[ "$(scripts/ci/bench-langs.sh </dev/null | sed -n 's/^bench_flow_default=//p')" = true ] || die "an empty list did not run the default flags"
# A package that the list narrows to one language must not be imported (transitively) by a package that runs every language: a change in it would move
# the bench of the other languages too, which the narrowing skips. The two sets are read from the script itself by probing each package of internal/.
# $1 is the script to probe; prints "<checked> <violations...>" where checked is the number of (narrow package, wide package) pairs checked.
import_check() {
  local script=$1 pkg out narrow=() wide=() n=0 bad=() d deps dep
  while IFS= read -r pkg; do
    d=${pkg#*/rivus/}
    out=$(printf '%s\n' "$d/x.go" | "$script" | sed -n 's/^bench_langs=//p')
    case "$out" in
      '["go","dart","rust"]') wide+=("$pkg") ;;
      '[]') ;;
      *) narrow+=("$pkg") ;;
    esac
  done < <(go list -deps ./cmd/rivus | grep '^github.com/yagihash/rivus/internal/') # what the rivus binary holds (cmd/rivus itself is not in the all-language side: it imports the Go front end and every language, and sorts them out by language); internal/testutil (tools of the scale watch) is not in it
  [ "${#narrow[@]}" -gt 0 ] || die "import check: no package is narrowed to one language"
  [ "${#wide[@]}" -gt 0 ] || die "import check: no package runs every language"
  for pkg in "${wide[@]}"; do
    deps=$(go list -deps "$pkg")
    for dep in "${narrow[@]}"; do
      n=$((n + 1))
      if grep -qx "$dep" <<<"$deps"; then bad+=("$pkg->$dep"); fi
    done
  done
  echo "$n ${bad[*]:-}"
}
r=$(import_check scripts/ci/bench-langs.sh)
checked=${r%% *}
[ "$checked" -gt 0 ] || die "import check ran no check"
[ "$r" = "$checked " ] || [ "$r" = "$checked" ] || die "a package narrowed to one language is imported by a package of every language: ${r#* }"
echo "bench-langs-select_test: $checked import checks (narrow package x all-language package)" >&2
# the check fails on a list that narrows a package an all-language package imports (made here: the first internal package that internal/taint imports is narrowed to Go)
mut=$(mktemp -d "$TMP_DIR/bench-langs-mut.XXXXXX")
cp scripts/ci/bench-langs.sh scripts/ci/combo-dirs.sh "$mut/"
dep=$(go list -deps ./internal/taint | grep '^github.com/yagihash/rivus/internal/' | grep -v '/internal/taint$' | sed -n 1p)
[ -n "$dep" ] || die "internal/taint imports no internal package to build the broken list with"
sed -i.bak "s#internal/ssacheck/\*) go=1#internal/ssacheck/*) go=1 ;; ${dep#*/rivus/}/*) go=1#" "$mut/bench-langs.sh"
r=$(import_check "$mut/bench-langs.sh")
rm -rf "$mut"
case "${r#* }" in *"->"*) ;; *) die "the import check did not fail on a broken list: $r" ;; esac
echo "bench-langs-select_test: broken list caught: ${r#* }" >&2
echo "bench-langs-select_test: ok" >&2
# bench_combos and script_tests: a pull request runs the combos only for their baselines and what measures them, the shell tests only for scripts/**, Makefile, make/**, workflows
ky() { local k=$1; shift; printf '%s\n' "$@" | scripts/ci/bench-langs.sh | sed -n "s/^$k=//p"; }
for p in scripts/bench/baselines/combos/go.json scripts/benchcmp/run.go scripts/ci/bench-combos.sh scripts/ci/bench-combos-measure.sh scripts/ci/combo-dirs.sh scripts/bench/loosen.json scripts/ci/lib.sh scripts/ci/bench-base-mode.sh scripts/bench/rivus-bench.version scripts/bench/fetch.sh scripts/bench/flow.sh scripts/bench/dart-extractor.sh scripts/bench/rust-lockfiles.sh make/30-bench.mk; do
  [ "$(ky bench_combos README.md "$p")" = true ] || die "$p did not run the combos"
done
for p in README.md internal/taint/x_test.go internal/taint/doc.go internal/taint/testdata/a.go cmd/rivus/x_test.go extractor/dart/README.md extractor/dart/test/a_test.dart extractor/rust/tests/a.rs scripts/bench/baselines/flow-default/go.json scripts/ci/bench-flow-default.sh scripts/benchcmp/doc.go .github/workflows/ci.yml; do
  [ "$(ky bench_combos "$p")" = false ] || die "$p ran the combos"
done
# the code of the analysis runs the combos, for the languages the path picks
for p in internal/taint/x.go cmd/rivus/analyze.go extractor/dart/lib/a.dart extractor/rust/src/a.rs internal/model/builtin/models/go-a.yaml; do
  [ "$(ky bench_combos "$p")" = true ] || die "$p did not run the combos"
done
# a path under extractor/ of no language picks no language, and so no combos either
[ "$(ky bench_langs extractor/other/a.x)" = '[]' ] || die "extractor/other picked a language"
[ "$(ky bench_combos extractor/other/a.x)" = false ] || die "no language, but the combos run"
c=$(printf 'extractor/dart/lib/a.dart\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_groups=//p')
case "$c" in *'"lang":"go"'* | *'"lang":"rust"'*) die "a Dart file ran another language: $c" ;; esac
case "$c" in *'"lang":"dart"'*'"dirs":"arg ret nest dyn xmod async try"'*) ;; *) die "a Dart file did not run the Dart combos: $c" ;; esac
# without the combos a job of the groups keeps flow, small and std, and a job of combos only is dropped
c=$(printf 'scripts/bench/baselines/flow/go.json\nscripts/bench/baselines/flow/dart.json\ninternal/taint/x_test.go\n' | scripts/ci/bench-langs.sh | sed -n 's/^bench_groups=//p')
case "$c" in *'"dirs":"a'* | *'"dirs":"d'* | *'"dirs":"r'* | *'"dirs":"x'* | *'"dirs":"n'*) die "a pull request without combos has directions: $c" ;; esac
[ "$(grep -o '"lang"' <<<"$c" | wc -l | tr -d ' ')" = 3 ] || die "jobs without the combos: $c"
# Go's small cells share a job with directions of the combos, so they keep that job when the combos do not run
case "$c" in *'"lang":"go","flow":false,"small":true,"std":false,"dirs":""}'*) ;; *) die "the small cells of Go have no job without the combos: $c" ;; esac
for p in scripts/ci/x.sh Makefile make/30-bench.mk .github/workflows/ci.yml; do
  [ "$(ky script_tests "$p")" = true ] || die "$p did not run the script tests"
done
for p in README.md internal/taint/x.go cmd/rivus/main.go extractor/dart/a.dart testdata/go/x.go skills/x/SKILL.md; do
  [ "$(ky script_tests "$p")" = false ] || die "$p ran the script tests"
done
for k in bench_combos script_tests; do
  [ "$(scripts/ci/bench-langs.sh --all </dev/null | sed -n "s/^$k=//p")" = true ] || die "--all did not run $k"
  [ "$(scripts/ci/bench-langs.sh </dev/null | sed -n "s/^$k=//p")" = true ] || die "an empty list did not run $k"
done
# bench_drift: a pull request runs the drift of index and analyze only for the core, the graph, the extractors and what measures it; main always
for p in internal/taint/x.go internal/valuecalls/x.go internal/graphdb/x.go internal/graphcheck/x.go internal/sg/x.go internal/ir/x.go internal/libfacts/x.go extractor/dart/lib/a.dart extractor/rust/src/a.rs cmd/rivus/index.go cmd/rivus/analyze_index.go cmd/rivus/graph.go scripts/benchcmp/drift.go scripts/bench/drift/bench.json scripts/ci/bench-drift.sh; do
  [ "$(ky bench_drift README.md "$p")" = true ] || die "$p did not run the drift"
done
for p in README.md internal/taint/x_test.go cmd/rivus/index_test.go cmd/rivus/main.go internal/report/x.go extractor/dart/README.md extractor/rust/tests/a.rs extractor/dart/test/a_test.dart extractor/rust/src/a_test.rs scripts/benchcmp/doc.go skills/x/SKILL.md; do
  [ "$(ky bench_drift "$p")" = false ] || die "$p ran the drift"
done
[ "$(scripts/ci/bench-langs.sh --all </dev/null | sed -n 's/^bench_drift=//p')" = true ] || die "--all did not run the drift"
[ "$(scripts/ci/bench-langs.sh </dev/null | sed -n 's/^bench_drift=//p')" = true ] || die "an empty list did not run the drift"
echo "bench-langs-select_test: drift ok" >&2
