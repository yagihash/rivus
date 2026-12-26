#!/usr/bin/env bash
# Usage: git diff --name-only HEAD^1 HEAD | scripts/ci/bench-langs.sh        (a pull request: the languages whose bench has to run)
#        scripts/ci/bench-langs.sh --all                                       (a push to main, a run by hand: every language)
# Writes `bench_langs=["go","dart"]` and `bench_groups=[{"lang":"go","flow":true,"small":true,"std":true,"dirs":"arg ret nest dyn"},...]` (the matrix of the job bench: bench_groups of combo-dirs.sh for each language, the measurements of a job)
# `bench_flow_default=true|false` (whether the measurement with the default flags runs; see the comment in the loop), `bench_combos=true|false` (whether the combos run: the directions of bench_groups; a pull request runs them when it changes their baselines, what measures them (the files reads_both lists: loosen.json, lib.sh, rivus-bench.version, the bench scripts ...) or the code of the analysis (cmd, internal, extractor; not tests, doc.go, README), main always) and `bench_drift=true|false` (whether the drift of index and analyze over rivus-bench runs: a pull request runs it only for the core, the graph, the extractors and what measures it; main always) and `script_tests=true|false` (whether all the tests of scripts/ci run, not only the guards: a pull request runs them for scripts/**, Makefile, make/** and .github/workflows/**, and any other pull request runs the tests whose paths script-tests-paths.sh lists; main always), in the format of $GITHUB_OUTPUT. The jobs bench and bench-flow-default build their matrix from these.
# A path that is not tied to one language (the tool, the scripts, the workflow, a testdata directory that is not known) runs every language: what is not known is run.
# A test file (cmd, internal, scripts; not scripts/benchcmp and scripts/scalecmp) and the known directories of testdata run no bench: no bench reads them.
# A path of one language (its extractor, a Go-only frontend package, a builtin model file of one language, its baselines under scripts/bench/baselines/<kind>/<lang>*.json) runs that language only.
# An empty list (nothing could be read) runs every language too.
set -euo pipefail
source "$(dirname "$0")/combo-dirs.sh"
langs_all="go dart rust"
# The files that both measurements read (the flow of values with the default flags, and the combos): the scripts that build and fetch what they measure, the shared ratchet and its loosened entries, the pinned rivus-bench. One place, so the two conditions do not drift apart.
reads_both() {
  case "$1" in
    scripts/bench/loosen.json | scripts/ci/bench-combos.sh | scripts/ci/bench-base-mode.sh | scripts/ci/lib.sh | scripts/ci/combo-dirs.sh | scripts/bench/flow.sh | scripts/bench/fetch.sh | \
      scripts/bench/dart-extractor.sh | scripts/bench/rust-lockfiles.sh | make/30-bench.mk | scripts/benchcmp/* | scripts/bench/rivus-bench.version) return 0 ;;
  esac
  return 1
}
go=0 dart=0 rust=0 n=0 dflt=0 cmb=0 st=0 drf=0

if [ "${1:-}" = --all ]; then
  go=1 dart=1 rust=1 n=1 dflt=1 cmb=1 st=1 drf=1
else
  while IFS= read -r p || [ -n "$p" ]; do
    [ -n "$p" ] || continue
    n=$((n + 1))
    # The combos (the directions of bench_groups) do not run in a pull request, but for the paths here: their baselines and what measures them, which includes what both measurements read (reads_both; doc.go and the tests of benchcmp are no exception, as below).
    case "$p" in
      scripts/benchcmp/doc.go | scripts/benchcmp/*_test.go) ;;
      scripts/bench/baselines/combos/* | scripts/ci/bench-combos*.sh) cmb=1 ;;
      *) if reads_both "$p"; then cmb=1; fi ;;
    esac
    # The combos also run for what changes the analysis: the code of cmd, internal and extractor (not a test file, a doc.go, a README, a test input, an extractor's own tests). Whether a
    # change that is only a comment counts cannot be read from the path: it runs. The languages are the ones this script picks below, so a Go-only package runs the Go combos only.
    case "$p" in
      cmd/*_test.go | internal/*_test.go | */doc.go | */README.md | */testdata/* | extractor/rust/tests/* | extractor/dart/test/* | extractor/*/*_test.*) ;;
      cmd/* | internal/* | extractor/*) cmb=1 ;;
    esac
    # The drift between `rivus index` and `rivus analyze -db` over the whole of rivus-bench (scripts/ci/bench-drift.sh) runs in a pull request only for the core and the graph
    # (what makes the calls, the paths and the graph), what measures it and its recorded counts; main always. A test file is not in the rivus binary (nor is a test of an extractor: Rust `tests/` and `*_test`, Dart `test/`).
    case "$p" in
      cmd/*_test.go | internal/*_test.go | extractor/*/README.md | extractor/rust/tests/* | extractor/dart/test/* | extractor/*/*_test.*) ;;
      internal/taint/* | internal/valuecalls/* | internal/graphdb/* | internal/graphcheck/* | internal/sg/* | internal/ir/* | internal/libfacts/* | extractor/* | \
        cmd/rivus/index*.go | cmd/rivus/analyze*.go | cmd/rivus/graph*.go | scripts/benchcmp/drift.go | scripts/bench/drift/* | scripts/ci/bench-drift.sh | \
        scripts/bench/rivus-bench.version | scripts/bench/fetch.sh | scripts/bench/dart-extractor.sh | scripts/bench/rust-lockfiles.sh) drf=1 ;;
    esac
    # All the tests of scripts/ci run in a pull request only for the scripts, the Makefile and its parts, the workflows; any other pull request runs only the tests whose paths match (`script-tests.sh guards`, script-tests-paths.sh).
    case "$p" in
      scripts/* | Makefile | make/* | .github/workflows/*) st=1 ;;
    esac
    # The measurement with the default flags (the job bench-flow-default and the three items of bench-small) does not run in a pull request, but for the paths here: its
    # baselines (flow-default, and the side flow_default of combos) and what measures it. A change that moves its numbers any other way is seen on main.
    # doc.go and the tests of benchcmp do not change what it measures: they are not an exception (the language selection below is unchanged).
    case "$p" in
      scripts/benchcmp/doc.go | scripts/benchcmp/*_test.go) ;;
      scripts/bench/baselines/flow-default/* | scripts/bench/baselines/combos/* | scripts/ci/bench-flow-default.sh | scripts/ci/bench-small.sh) dflt=1 ;;
      *) if reads_both "$p"; then dflt=1; fi ;;
    esac
    case "$p" in
      extractor/*/README.md) ;; # the README right under an extractor runs no bench (the filters of `changes` leave it out too)
      extractor/dart/*) dart=1 ;;
      extractor/rust/*) rust=1 ;;
      # the tests of a bench's measuring (what it counts and how) are the tool: run everything
      scripts/benchcmp/* | scripts/scalecmp/*) go=1 dart=1 rust=1 ;;
      # a test file is not in the rivus binary and not in benchcmp: no bench
      cmd/*_test.go | internal/*_test.go | scripts/*_test.go) ;;
      # the fixtures of rivus itself. No bench reads them: the benches run rivus on rivus-bench (scripts/bench/fetch.sh), and the scale watch on what goscalegen and
      # rivus-bench generate; nothing under scripts/benchcmp, scripts/scalecmp, scripts/ci/bench-*.sh, scripts/ci/scale-watch*.sh or make/30-bench.mk names a testdata directory (make/40-testdata.mk serves go test only: no bench job runs it).
      # Only the directories that exist are listed: a new one is not known, and runs every language (the last pattern of testdata/*).
      testdata/dart | testdata/dart/* | testdata/dart-* | testdata/dogfood/* | testdata/examples/* | testdata/gcp/* | testdata/go | testdata/go/* | testdata/go-* | testdata/ir/* | \
        testdata/rust-* | testdata/scc/* | testdata/scccoarse/* | testdata/zoo/* | testdata/zoo-dart | testdata/zoo-dart/* | testdata/zoo-dart-* | testdata/zoo-go | testdata/zoo-go/* | testdata/zoo-go-* | \
        testdata/zoo-rust | testdata/zoo-rust/* | testdata/zoo-rust-*) ;;
      scripts/bench/baselines/*/dart*.json) dart=1 ;;
      scripts/bench/baselines/*/rust*.json) rust=1 ;;
      scripts/bench/baselines/*/go*.json) go=1 ;;
      extractor/*) ;; # another extractor directory: no bench
      # a package or a file of one language only (found with `go list` imports): that language's bench only. The frontends are named one by one, so a new package under
      # internal/frontend is not known and runs every language. A malformed builtin model fails `go test`, which a pull request always runs; a mistake that reaches across languages is seen on main.
      internal/frontend/gossa/* | internal/frontend/goir/* | internal/frontend/accept/* | internal/callgraph/* | internal/ssacheck/*) go=1 ;;
      internal/model/builtin/models/go-*.yaml | internal/model/builtin/models/go-*.dead-allow | internal/packs/models/go-*.yaml | internal/packs/models/go-*.dead-allow) go=1 ;;
      internal/model/builtin/models/dart-*.yaml | internal/model/builtin/models/dart-*.dead-allow | internal/packs/models/dart-*.yaml | internal/packs/models/dart-*.dead-allow) dart=1 ;;
      internal/model/builtin/models/rust-*.yaml | internal/model/builtin/models/rust-*.dead-allow | internal/packs/models/rust-*.yaml | internal/packs/models/rust-*.dead-allow) rust=1 ;;
      go.mod | go.sum | Makefile | cmd/* | internal/* | scripts/* | make/* | testdata/* | .github/workflows/ci.yml | .github/workflows/pages.yml) go=1 dart=1 rust=1 ;;
      # what no bench reads (the other workflows and settings, the documents, the skills)
      .github/* | README.md | */README.md | CHANGELOG.md | LICENSE | renovate.json | skills/* | docs/*) ;;
      # a path that is not known (a new top-level directory ...) runs every language
      *) go=1 dart=1 rust=1 ;;
    esac
  done
  # a list that was empty (a failed `git diff`) is not "nothing changed"
  if [ "$n" -eq 0 ]; then go=1 dart=1 rust=1 dflt=1 cmb=1 st=1 drf=1; fi
fi

langs=() sep="" json="["
for l in $langs_all; do
  eval "on=\$$l"
  [ "$on" = 1 ] || continue
  langs+=("$l")
  json+="$sep\"$l\""
  sep=","
done
json+="]"
# no language, no job of the matrix: the combos have nothing to run on, and must not start an empty job
if [ ${#langs[@]} -eq 0 ]; then cmb=0; fi
# the matrix of the job bench: bench_groups of combo-dirs.sh for each language, one entry per line (flow, small and std as booleans, the directions of the combos in `dirs`)
combos="[" sep=""
for l in "${langs[@]}"; do
  while IFS= read -r g; do
    flow=false small=false std=false dirs=""
    for m in $g; do
      case "$m" in
        flow) flow=true ;;
        small) small=true ;;
        std) std=true ;;
        *) if [ "$cmb" = 1 ]; then dirs+="${dirs:+ }$m"; fi ;;
      esac
    done
    # a job that held only combos has nothing to measure now
    if [ "$flow" = false ] && [ "$small" = false ] && [ "$std" = false ] && [ -z "$dirs" ]; then continue; fi
    combos+="$sep{\"lang\":\"$l\",\"flow\":$flow,\"small\":$small,\"std\":$std,\"dirs\":\"$dirs\"}"
    sep=","
  done < <(bench_groups "$l")
done
combos+="]"
echo "bench_langs=$json"
echo "bench_groups=$combos"
# the matrix of the job bench-flow-default (default_groups of combo-dirs.sh for each language, the directions of a job in `parts`)
dg="[" sep=""
for l in "${langs[@]}"; do
  while IFS= read -r g; do
    dg+="$sep{\"lang\":\"$l\",\"parts\":\"$g\"}"
    sep=","
  done < <(default_groups "$l")
done
dg+="]"
echo "bench_default_groups=$dg"
# true on a push to main and a run by hand (--all); in a pull request only when one of the paths above changed
if [ "$dflt" = 1 ]; then echo "bench_flow_default=true"; else echo "bench_flow_default=false"; fi
if [ "$cmb" = 1 ]; then echo "bench_combos=true"; else echo "bench_combos=false"; fi
if [ "$drf" = 1 ]; then echo "bench_drift=true"; else echo "bench_drift=false"; fi
if [ "$st" = 1 ]; then echo "script_tests=true"; else echo "script_tests=false"; fi
