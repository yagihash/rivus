package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphcheck"
)

func TestDriftMarkdown(t *testing.T) {
	rep := &driftReport{Langs: map[string]*driftLang{
		"go": {Fixtures: 3, Counts: graphcheck.Counts{graphcheck.HopIsEdge: 2, graphcheck.SameCalls: 1}, Hops: graphcheck.HopStats{Hops: 10, Checked: 8, Unmodeled: 1}, Notes: []string{"f: unreadable"}},
	}}
	md := driftMarkdown(rep)
	for _, want := range []string{"| go | 3 | 2 | 1 | 0 | 10 | 8 | 1 |", "go note: f: unreadable"} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in\n%s", want, md)
		}
	}
	if !strings.Contains(driftMarkdown(&driftReport{}), "not measured") {
		t.Error("an empty report must say it measured nothing")
	}
}
