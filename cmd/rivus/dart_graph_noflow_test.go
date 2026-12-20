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
	rules := filepath.Join(t.TempDir(), "rules.yaml")
	write(t, rules, "ruleset: t/fl@1\nsources:\n  - symbol: package:fieldlisten/lib.dart#nothing\n    labels: [user_input]\nsinks:\n  - symbol: package:fieldlisten/lib.dart#nosink\n    category: test\n")
	tmp := t.TempDir()
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, "index", "-ir", f.ir, "-rules", rules, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-graph", db)
	adds := 0
	for _, l := range parseCalls(t, out) {
		if !strings.Contains(l.Name, "add") || (l.Callee != nil && !strings.Contains(l.Callee.Symbol, "StreamController.add")) {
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
