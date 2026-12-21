#!/usr/bin/env bash
# EXPERIMENT (draft only): the same rivus with and without the standard library's bodies, on an empty program, a small
# program that uses the std and rivus itself. Writes one JSON per run and a table to exp-out/.
set -uo pipefail
out=exp-out; mkdir -p "$out"; rm -rf /tmp/exp-empty /tmp/exp-small; mkdir -p /tmp/exp-empty /tmp/exp-small
go build -o ./rivus ./cmd/rivus || exit 1
printf 'module ex\ngo 1.27\n' >/tmp/exp-empty/go.mod; printf 'package main\n\nfunc main() {}\n' >/tmp/exp-empty/main.go
printf 'module ex\ngo 1.27\n' >/tmp/exp-small/go.mod
cat >/tmp/exp-small/main.go <<'EOG'
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"slices"
	"sync"
)

func main() {
	var mu sync.Mutex
	mu.Lock()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var m map[string]string
		json.NewDecoder(r.Body).Decode(&m)
		a := slices.Clone([]string{r.URL.Query().Get("x"), m["y"]})
		exec.Command("sh", "-c", a[0]).Run()
		fmt.Fprintln(w, "ok")
	})
	http.ListenAndServe(":0", nil)
}
EOG
abs=$PWD
run() { # name dir mode args...
  local name=$1 dir=$2 mode=$3; shift 3
  local t0=$(date +%s.%N)
  ( cd "$dir" && RIVUS_EXP_STD_REPLACED=$mode RIVUS_EXP_STD_LOG=$abs/$out/log-$name-$mode.jsonl /usr/bin/time -v -o $abs/$out/time-$name-$mode.txt timeout 900 "$abs/rivus" analyze "$@" >"$abs/$out/$name-$mode.json" 2>"$abs/$out/$name-$mode.err" )
  echo "$name mode=$mode exit=$? wall=$(echo "$(date +%s.%N) - $t0" | bc)" | tee -a "$out/runs.txt"
}
for m in 0 1; do
  run empty /tmp/exp-empty $m .
  run small /tmp/exp-small $m .
  run self-d1 "$abs" $m -rules testdata/dogfood/rules.yaml -dep-depth 1 -timeout 300s ./...
  run self-full "$abs" $m -rules testdata/dogfood/rules.yaml -timeout 600s ./...
done
{
echo "| run | mode | findings | functions | summary_elems | passes | converged | duration_ms | peak MB (summary) | max RSS MB (time) | wall (time) |"
echo "|---|---|---:|---:|---:|---:|---|---:|---:|---:|---|"
for n in empty small self-d1 self-full; do for m in 0 1; do
  f=$out/$n-$m.json; t=$out/time-$n-$m.txt
  rss=$(awk -F: '/Maximum resident/ {printf "%d", $2/1024}' "$t" 2>/dev/null); wall=$(awk '/Elapsed/ {print $NF}' "$t" 2>/dev/null)
  jq -r --arg n $n --arg m $m --arg rss "$rss" --arg wall "$wall" '"| \($n) | \($m) | \(.findings|length) | \(.stats.functions) | \(.stats.summary_elems) | \(.stats.passes) | \(.stats.converged) | \(.stats.duration_ms) | \((.summary.memory_peak_bytes // 0)/1048576|floor) | \($rss) | \($wall) |"' "$f" 2>/dev/null || echo "| $n | $m | (no output) |"
done; done
} | tee "$out/table.md" >>"${GITHUB_STEP_SUMMARY:-/dev/null}"
exit 0
