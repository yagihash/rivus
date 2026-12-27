package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// A graph made by "rivus index" alone has no layer of the flow, so the listener that a StreamController.add reaches is not known
// there: the call of add says it did not follow (implicit_callee_unknown) and has no callee, not "no_candidates" and not a
// guessed edge.
func TestDartGraphStreamAddNotFollowedWithoutFlow(t *testing.T) {
	t.Parallel()
	f := dartFixture(t, "fieldlisten")
	rules := modelAndRules(t, `model: test/dart_graph_noflow
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:fieldlisten/lib.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: package:fieldlisten/lib.dart#nosink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	tmp := t.TempDir()
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, append([]string{"index", "-ir", f.ir, "-no-project-rules", "-db", db}, rules...)...)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)
	adds := 0
	for _, l := range parseCalls(t, out) {
		if !strings.HasSuffix(l.Name, "StreamController.add") {
			continue
		}
		adds++
		if l.Unresolved != "implicit_callee_unknown" || l.Callee != nil {
			t.Errorf("%s: unresolved %q callee %v, want implicit_callee_unknown with no callee", l.Site, l.Unresolved, l.Callee)
		}
	}
	if adds == 0 {
		t.Errorf("no call of StreamController.add in the graph\n%s", out)
	}
}
