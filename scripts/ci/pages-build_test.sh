#!/usr/bin/env bash
# Checks scripts/ci/pages-build.sh on a sample of the output of bench-flow: the same commit twice (one line of history), another commit (two),
# no history (starts empty), and an empty artifact (fails). Usage: scripts/ci/pages-build_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/pages-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mk() { # <dir> <rivus sha>
  mkdir -p "$1"
  printf 'lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\ngo\tassignstmt--define\tassignstmt\ta1\tf\tmain.go:5:2\tmain.go:6:3\ttrue\tfalse\tmatch\ngo\tbinaryexpression--plus\tbinaryexpression\tb<1>\tg\tmain.go:9\tmain.go:10\ttrue\ttrue\tsilent_miss\ngo\tcall\tcall\tc1\th\tmain.go:1\tmain.go:2\tfalse\tfalse\tcontrol_ok\n' > "$1/rows.tsv"
  printf '# rivus\n\n- rivus: %s\n- rivus-bench: 31287a9595db55b5cf791989b62f73924f28d43e\n- languages: go\n' "$2" > "$1/summary.md"
}
check() { [ "$2" = "$3" ] || die "$1: got '$2', want '$3'"; }
mk "$t/a1" aaaa; mk "$t/a2" bbbb
scripts/ci/pages-build.sh "$t/a1" "$t/site" >/dev/null 2>&1 || die "first run failed"
scripts/ci/pages-build.sh "$t/a1" "$t/site" >/dev/null 2>&1 || die "rerun failed"
check "lines after the same commit twice" "$(wc -l < "$t/site/history.jsonl" | tr -d ' ')" 1
cp "$t/site/index.html" "$t/index1.html"
scripts/ci/pages-build.sh "$t/a1" "$t/site" >/dev/null 2>&1
cmp -s "$t/index1.html" "$t/site/index.html" || die "the page is not the same for the same input"
scripts/ci/pages-build.sh "$t/a2" "$t/site" >/dev/null 2>&1 || die "second commit failed"
check "lines after another commit" "$(wc -l < "$t/site/history.jsonl" | tr -d ' ')" 2
check "order of history" "$(jq -r .rivus "$t/site/history.jsonl" | paste -sd, -)" "aaaa,bbbb"
check "total match" "$(jq .total.match "$t/site/coverage.json")" 1
check "kind count" "$(jq '.langs.go.kinds.binaryexpression.silent_miss' "$t/site/coverage.json")" 1
check "bench sha" "$(jq -r .rivus_bench "$t/site/coverage.json")" 31287a9595db55b5cf791989b62f73924f28d43e
grep -q 'rivus-bench/blob/31287a9595db55b5cf791989b62f73924f28d43e/fixtures/go/assignstmt--define/main.go#L5' "$t/site/index.html" || die "no link to the row"
grep -q 'b&lt;1&gt;' "$t/site/index.html" || die "the id is not escaped"
! grep -qi '<script\|http-equiv' "$t/site/index.html" || die "script in the page"
mkdir "$t/empty"
! scripts/ci/pages-build.sh "$t/empty" "$t/site2" >/dev/null 2>&1 || die "an empty artifact passed"
echo "pages-build_test: ok" >&2
