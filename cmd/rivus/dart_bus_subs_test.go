package main

import (
	"strings"
	"testing"
)

// The subscribers of an event bus that the topic of an event does not tell apart, as the programs of rivus-bench have them
// (testdata/dart/cases/bus_subs): a case is a function that sends one event with a source in its text, and the test says whether a
// finding goes from that function to the sink of a subscriber. F: the flow is real, there must be a finding. X: there is none to be
// had, and rivus still reports one (a known false positive; the change that removes it makes the case C, and C is checked as "no
// finding"). Both without and with -numeric-taint.
func TestDartBusSubs(t *testing.T) {
	t.Parallel()
	type pair struct{ source, sink string }
	cases := []struct {
		pair pair
		kind byte // 'F', 'X' or 'C'
	}{
		{pair{"orderToAuditF", "Out.audit"}, 'F'},
		{pair{"loginToAuditF", "Out.audit"}, 'F'},
		{pair{"loginToMetricF", "Out.metric"}, 'F'},
		// the auditor is subscribed to orders and logins: a note reaches it because the topics of the entries are one set
		{pair{"noteToAuditX", "Out.audit"}, 'X'},
		// the counter is subscribed to orders and logins and only the closure of the note line hides the text: the closures of the
		// two Func are one field
		{pair{"noteToMetricX", "Out.metric"}, 'X'},
	}
	fx := dartFixture(t, "bus_subs")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		got := map[pair]bool{}
		for _, f := range fx.analyze(t, flags).Findings {
			name := func(fn string) string { return fn[strings.LastIndex(fn, "#")+1:] }
			got[pair{name(f.Source.Func), name(f.Sink.Func)}] = true
		}
		for _, c := range cases {
			// F and X are both seen today; C is the one that must not be
			if want := c.kind != 'C'; got[c.pair] != want {
				t.Errorf("%v: %s -> %s: finding = %v, want %v (%c)", flags, c.pair.source, c.pair.sink, got[c.pair], want, c.kind)
			}
		}
	}
}
