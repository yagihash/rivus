package main

import (
	"encoding/json"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// wsModel is the model file of the workspace (newWorkspace): lib.Source gives data from outside, lib.Sink is a use of
// it and lib.Sanitize drops it. A test adds its rows after it, as items of entries, and its `bodies` after those.
const wsModel = `model: test/ws
language: go
labels:
  used_as: [{name: test/sink.ws, means: the sink of the workspace}]
entries:
- function: example.com/tmp/lib.Source
  value_from: [{at: result, label: http.request}]
- function: example.com/tmp/lib.Sink
  used_as: [{at: args, label: test/sink.ws}]
- function: example.com/tmp/lib.Sanitize
  moves: [{from: args, to: result}]
  adds_check: [{label: checked.for_every_rule, at: result}]
`

// wsModelRules is the rule file that goes with wsModel.
const wsModelRules = `rules:
- rule: ws
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.ws}]}]
`

// runCutRows runs the rows of a test beside wsModel on a workspace with libExtra added to lib and main as its program.
func runCutRows(t *testing.T, libExtra, rows, main string) (rep report.Report) {
	t.Helper()
	w := newWorkspace(t)
	w.write("lib/lib.go", wsLib+libExtra)
	w.write("main/main.go", main)
	args := append([]string{"analyze"}, modelAndRules(t, wsModel+rows, wsModelRules)...)
	if err := json.Unmarshal(w.run(append(args, "./main")...), &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}
