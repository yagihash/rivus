#!/usr/bin/env bash
# Checks scripts/bench/from-ci.sh with a directory of small fake artifacts (-d; `gh run download` is not used: the real run is checked by hand, see the body of the pull
# request) and baselines of its own (FROM_CI_BASELINES, FROM_CI_BASE_DIR): the numbers of the run are written into every baseline, a second run changes nothing,
# a worse count writes nothing, names the count and leaves loosen.json alone, and a run without an artifact fails. Usage: scripts/ci/bench-from-ci_test.sh
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/combo-dirs.sh"
t=$(mktemp -d "$TMP_DIR/bench-from-ci-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
header=$'lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox\tuncertainty_kinds\ttype\tsink_type'
rows() { # rows <class of the third row>: three rows of go
  printf '%s\n' "$header"
  local i c
  for i in 1 2 3; do
    c=match; [ "$i" = 3 ] && c=$1
    printf 'go\tfx\tk\tid%s\tf\ta.go:1:1\ta.go:2:1\ttrue\tfalse\t%s\tfalse\tfalse\t\tint\t\n' "$i" "$c"
  done
}
combos() { # combos <key> <match> [flags]: a combos.json with one context
  printf '{"rivus_flags":[%s],"languages":["%s"],"no_truth":[],"flow":{"%s":{"rows":3,"total":{},"contexts":{"call":{"rows":3,"classes":{"match":%s,"silent_miss":1}}}}},"calls":%s,"out_of_scope":{"%s":0}}\n' \
    "${3:-}" "$1" "$1" "$2" "$([ -n "${3:-}" ] && echo '{"'"$1"'":{"total":{"lines":2,"edge":2,"extra":1},"contexts":{"call":{"lines":2,"edge":2}}}}' || echo null)" "$1"
}
programs() { # programs <calls>: the counts of one program of go; the default flags have no calls (null)
  printf '{"rivus_flags":[],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"p":{"rows":3,"classes":{"match":2,"silent_miss":1},"reasons":{}}},"total":{"rows":3,"classes":{},"reasons":{}}}},"calls":%s,"out_of_scope":{"go":0}}\n' "$1"
}
axes() { # axes: the counts of one fixture of go (the key of a fixture is <axis>--<variant>)
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"ctx--local":{"rows":3,"classes":{"match":2,"silent_miss":1},"reasons":{}}},"total":{"rows":3,"classes":{},"reasons":{}}}},"axes":{"go":{}},"fixtures":{"go":{}}}\n'
}
codegen() { # codegen: the counts of one fixture of go (the key of a fixture is <shape>--<mechanism>)
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{"accessor--generate-func":{"rows":3,"classes":{"match":2,"silent_miss":1},"reasons":{}}},"total":{"rows":3,"classes":{},"reasons":{}}}},"calls":{"go":{"programs":{"accessor--generate-func":{"lines":2,"edge":2}},"total":{"lines":2,"edge":2}}},"shapes":{"go":{}},"fixtures":{"go":{}}}\n'
}
artifacts() { # artifacts <dir> <class of the third flow row>
  local a=$1 d
  mkdir -p "$a/bench-flow-go" "$a/bench-flow-default-go-rows" "$a/bench-programs-go/default" "$a/bench-axes-go" "$a/bench-codegen-go" "$a/bench-std-go"
  rows "$2" >"$a/bench-flow-go/rows.tsv"
  printf '\n### drift (index and analyze -graph)\n\n| language | fixtures | hop_is_edge | same_calls | traced_in_calls | hops | checked | unmodeled |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n| go | 3 | 2 | 1 | 0 | 10 | 8 | 1 |\n' >"$a/bench-flow-go/drift.md"
  printf '## Programs\n\n### Metrics (per language)\n\n- precision = x\n\n| language | group | precision | recall | with implicit | no caveat | control_shared | control_data_dependent |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |\n| go | total | 9/10 (90.0%%) | 8/10 (80.0%%) | 8/10 (80.0%%) | 7/8 (87.5%%) | 0 | 0 |\n\n#### go: reasons\n\n| reason | x |\n| --- | --- |\n| r | 1 |\n' >"$a/bench-programs-go/summary.md"
  mkdir -p "$a/self-analysis"
  echo '{"summary_elems":1000,"functions":40,"passes":2,"seconds":3}' >"$a/self-analysis/self-analysis.json"
  rows match >"$a/bench-flow-default-go-rows/rows.tsv"
  echo '{"go":{"lines":2,"edge":2,"silent_miss":0,"implicit_edge":0,"implicit_no_edge":0,"uncertain":0,"implicit_uncertain":0,"extra":0,"extra_unprobed":0,"static_edge":0,"static_uncertain":0,"static_silent_miss":0}}' >"$a/bench-flow-go/calls.json"
  for d in $(combo_dirs go); do
    mkdir -p "$a/bench-flow-default-go-$d"
    if [ "$d" = arg ]; then combos go 2; else combos "go:$d" 2; fi >"$a/bench-flow-default-go-$d/combos.json"
    mkdir -p "$a/bench-combos-go-$d"
    if [ "$d" = arg ]; then combos go 2 '"-numeric-taint"'; else combos "go:$d" 2 '"-numeric-taint"'; fi >"$a/bench-combos-go-$d/combos.json"
  done
  programs '{"go":{"programs":{"p":{"lines":2,"edge":2}},"total":{"lines":2,"edge":2,"extra":1}}}' >"$a/bench-programs-go/programs.json"
  programs null >"$a/bench-programs-go/default/programs.json"
  axes >"$a/bench-axes-go/axes.json"
  codegen >"$a/bench-codegen-go/codegen.json"
  printf '{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"kinds":{"strings":{"total":{"rows":3,"classes":{}},"carries":{"whole":{"rows":3,"classes":{"match":2,"silent_miss":1}}}}},"total":{"total":{"rows":3,"classes":{}},"carries":{}}}}}\n' >"$a/bench-std-go/std.json"
}
files="flow flow-default calls combos programs axes codegen std"
mkdir -p "$t/bl" "$t/empty" "$t/loosen"
for f in $files; do mkdir "$t/bl/$f"; done
run() { # run <artifacts> [base dir]
  env -u PR_NUMBER FROM_CI_BASELINES="$t/bl" FROM_CI_BASE_DIR="${2:-$t/empty}" scripts/bench/from-ci.sh -d "$1" go >"$t/out" 2>"$t/log"
}
loosen_before=$(cat scripts/bench/loosen.json)

# the first run fills every baseline (the base has none: not checked)
artifacts "$t/a1" silent_miss
run "$t/a1" || { cat "$t/log"; die "the first run failed"; }
for f in $files; do [ "$(jq -s 'add | length' "$t/bl/$f"/*.json)" -gt 0 ] || die "$f was not written"; done
grep -q 'match: 0 -> 2\|go/match: (none) -> 2\|match: (none) -> 2' "$t/log" || { cat "$t/log"; die "the counts that changed are not printed"; }
# stdout is the block for the body: precision and recall, the three drift counts and the self-analysis, as they stand in the artifacts
for want in '## CI measurements' '| go | total | 9/10 (90.0%) | 8/10 (80.0%) |' '| go | 3 | 2 | 1 | 0 | 10 | 8 | 1 |' 'per function: 25' 'traced_in_calls'; do
  grep -qF -- "$want" "$t/out" || { cat "$t/out"; die "the block for the body lacks: $want"; }
done
grep -q '#### go' "$t/out" && die "the block holds more than the metrics table"
# a run without the drift says so
cp -r "$t/a1" "$t/a1x"; rm "$t/a1x/bench-flow-go/drift.md"
cp -r "$t/bl" "$t/blx"
run "$t/a1x" || { cat "$t/log"; die "a run without drift.md failed"; }
grep -q 'not measured in this run' "$t/out" || die "a run without drift.md does not say the drift was not measured"
# the notes of graphcheck under the table of the drift are in the block
cp -r "$t/a1" "$t/a1n"; printf '\n- go note: fx: could not read\n' >>"$t/a1n/bench-flow-go/drift.md"
run "$t/a1n" || { cat "$t/log"; die "a run with a drift note failed"; }
grep -qxF -- '- go note: fx: could not read' "$t/out" || { cat "$t/out"; die "the note of the drift is not in the block"; }
# the report of self-check.sh puts the ratio into the block; a function cut by the clock is counted
cp -r "$t/a1" "$t/a1r"
printf '{"summary_elems":1100,"functions":40,"func_timeouts":3}\n' >"$t/a1r/self-analysis/self-analysis.json"
printf '## Self-analysis\n\n| | this PR | base | ratio |\n|---|---|---|---|\n| summary_elems | 1100 | 1000 | 10.0%% |\n' >"$t/a1r/self-analysis/self-check.md"
run "$t/a1r" || { cat "$t/log"; die "a run with a report of the self-analysis failed"; }
for want in '| summary_elems | 1100 | 1000 | 10.0% |' 'func_timeouts: 3'; do
  grep -qF -- "$want" "$t/out" || { cat "$t/out"; die "the block for the body lacks: $want"; }
done
grep -q '^## Self' "$t/out" && die "the heading of the report is in the block"
# a run that kept only the self-analysis writes the block and no baseline
mkdir -p "$t/a1s"; cp -r "$t/a1/self-analysis" "$t/a1s/"
env FROM_CI_BASELINES="$t/bl" FROM_CI_BASE_DIR="$t/empty" scripts/bench/from-ci.sh -d "$t/a1s" >"$t/out" 2>"$t/log" || { cat "$t/log"; die "a run with the self-analysis only failed"; }
grep -q 'per function: 25' "$t/out" && [ "$(grep -c 'not measured in this run' "$t/out")" -ge 3 ] || { cat "$t/out"; die "the block of a run with the self-analysis only is wrong"; }
diff -r "$t/blx" "$t/bl" >/dev/null || die "these runs changed a baseline"
# of several languages, each one without a table has a line of its own under the tables of the others (the run fails later, on the artifacts dart lacks, after the block)
cp -r "$t/a1" "$t/a1l"; mkdir "$t/a1l/bench-flow-dart"
env FROM_CI_BASELINES="$t/bl" FROM_CI_BASE_DIR="$t/empty" scripts/bench/from-ci.sh -d "$t/a1l" >"$t/out" 2>"$t/log" && die "a run with a bare bench-flow-dart passed"
grep -qF -- '| go | 3 | 2 | 1 | 0 | 10 | 8 | 1 |' "$t/out" && [ "$(sed -n '/^### drift/,/^### self/p' "$t/out" | grep -cxF -- '- dart: not measured in this run')" = 1 ] || { cat "$t/out"; die "the drift of go and the line for dart are not both in the block"; }
# a summary.md of the programs that is missing or has no metrics table fails
cp -r "$t/a1" "$t/a1m"; rm "$t/a1m/bench-programs-go/summary.md"
run "$t/a1m" && die "programs without summary.md passed"
grep -q 'bench-programs-go/summary.md is missing' "$t/log" || { cat "$t/log"; die "the failure does not name summary.md"; }
cp -r "$t/a1" "$t/a1y"; printf 'nothing\n' >"$t/a1y/bench-programs-go/summary.md"
run "$t/a1y" && die "a summary without the metrics table passed"
# the same run again: nothing changes
cp -r "$t/bl" "$t/base"
run "$t/a1" "$t/base" || { cat "$t/log"; die "the same run failed"; }
grep -q 'nothing changed' "$t/log" || die "a second run changed something: $(cat "$t/log")"
# a better count is written, item by item
artifacts "$t/a2" match
run "$t/a2" "$t/base" || { cat "$t/log"; die "a better run failed"; }
grep -q 'silent_miss: 1 -> 0' "$t/log" && grep -q 'match: 2 -> 3' "$t/log" || { cat "$t/log"; die "the better counts are not printed"; }
[ "$(jq '.go.match' "$t/bl/flow/go.json")" = 3 ] || die "flow/go.json does not hold the better count"
# a worse count (against the base, which now holds the better one) writes nothing and names the count
cp -r "$t/bl" "$t/base2"
cp -r "$t/bl" "$t/before"
run "$t/a1" "$t/base2" && die "a worse run passed"
grep -q 'go: match 3 -> 2 (worse)' "$t/log" || { cat "$t/log"; die "the worse count is not named"; }
grep -q 'loosen.json' "$t/log" || die "the log does not say loosen.json is needed"
diff -r "$t/before" "$t/bl" >/dev/null || die "a worse run wrote a baseline"
[ "$(cat scripts/bench/loosen.json)" = "$loosen_before" ] || die "loosen.json was touched"
# a run that lacks an artifact fails
rm -r "$t/a2/bench-std-go"
run "$t/a2" "$t/base2" && die "a run without bench-std-go passed"
# an artifact the list of pages-artifacts.sh names but the download lacks (a name that does not fit) fails, whichever it is
for n in bench-flow-default-go-rows bench-flow-default-go-nest bench-axes-go bench-combos-go-dyn; do
  rm -rf "$t/a4"; cp -r "$t/a1" "$t/a4"; rm -r "$t/a4/$n"
  run "$t/a4" "$t/empty" && die "a run without $n passed"
  grep -q "$n" "$t/log" || { cat "$t/log"; die "the failure does not name $n"; }
done
# a run of a pull request that measured neither the default flags nor the combos writes the block and the other baselines, and keeps those two
rm -rf "$t/a5" "$t/bl5"; artifacts "$t/a5" match; rm -r "$t"/a5/bench-flow-default-* "$t"/a5/bench-combos-*
cp -r "$t/bl" "$t/bl5"; rm -rf "$t/bl"; cp -r "$t/before" "$t/bl"
cp -r "$t/a1/bench-programs-go/summary.md" "$t/a5/bench-programs-go/"
jq '.go.match = 2 | .go.silent_miss = 1' "$t/bl/flow/go.json" >"$t/c.json" && cp "$t/c.json" "$t/bl/flow/go.json"
cp -r "$t/bl" "$t/kept"
run "$t/a5" "$t/empty" || { cat "$t/log"; die "a run without the default flags and the combos failed"; }
grep -q '## CI measurements' "$t/out" || die "no block"
[ "$(jq '.go.match' "$t/bl/flow/go.json")" = 3 ] || die "flow/go.json was not written"
diff -r "$t/kept/flow-default" "$t/bl/flow-default" >/dev/null && diff -r "$t/kept/combos" "$t/bl/combos" >/dev/null || die "a baseline that was not measured changed"
grep -q 'did not measure the default flags' "$t/log" && grep -q 'did not measure the combos' "$t/log" || { cat "$t/log"; die "the log does not say what was kept"; }
rm -rf "$t/bl"; mv "$t/bl5" "$t/bl"
# a name with a control character in an artifact does not reach the log
cp -r "$t/a1" "$t/a3"
jq '.flow["go"].contexts |= with_entries(.key |= "c\u001b[31mx")' "$t/a3/bench-combos-go-arg/combos.json" >"$t/c.json" && mv "$t/c.json" "$t/a3/bench-combos-go-arg/combos.json"
rm -rf "$t/bl3"; mkdir "$t/bl3"; for f in $files; do mkdir "$t/bl3/$f"; done
env -u PR_NUMBER FROM_CI_BASELINES="$t/bl3" FROM_CI_BASE_DIR="$t/empty" scripts/bench/from-ci.sh -d "$t/a3" go >"$t/log" 2>&1 || { cat "$t/log"; die "the run with a control character failed"; }
grep -q 'c?\[31mx' "$t/log" || { cat "$t/log"; die "the name with a control character is not printed with ? "; }
grep -q $'\033' "$t/log" && die "an escape character reached the log"
# the jobs of two languages are one document: both languages stay after merge_json (shared with pages-merge.sh), for combos and programs
for k in combos programs axes; do
  for l in go dart; do
    mkdir -p "$t/m/$l"
    printf '{"rivus_flags":["-numeric-taint"],"languages":["%s"],"no_truth":[],"flow":{"%s":{"rows":1}},"calls":{"%s":{"total":{"lines":1}}},"out_of_scope":{"%s":0}}\n' "$l" "$l" "$l" "$l" >"$t/m/$l/$k.json"
  done
  [ "$(merge_json "$t/m/go/$k.json" "$t/m/dart/$k.json" | jq -c '[(.languages | sort), (.flow | keys | sort), (.calls | keys | sort), (.out_of_scope | keys | sort)]')" = '[["dart","go"],["dart","go"],["dart","go"],["dart","go"]]' ] || die "merge_json lost a language ($k)"
done
echo "bench-from-ci_test: ok" >&2
