package probe

import (
	"reflect"
	"testing"
)

// The flows of a function that no row names, and of one that was cut, are not among the flows by verdict; those compared
// trusting rows are counted apart, but for what is not in the row.
func TestTallyCountsApart(t *testing.T) {
	entries := []Entry{{From: "arg0", To: "result0", Verdict: NotInRow}}
	got := TallyOf([]PackageReport{{Outcome: Done, Report: &Report{Funcs: []FuncReport{
		{Symbol: "p.Rowed", Entries: entries},
		{Symbol: "p.Unrowed", NoRow: true, Entries: entries},
		{Symbol: "p.Cut", Cut: true, Entries: entries},
		// of what was compared trusting rows, the flows that the body has are counted with the others
		{Symbol: "p.Trusted", Trusted: &Trust{}, Entries: []Entry{entries[0], {From: "arg1", Verdict: Match}}},
	}}}})
	want := Tally{Flows: map[Verdict]int{NotInRow: 2}, Trusted: 1, TrustedFlows: map[Verdict]int{Match: 1}, Cut: map[Outcome]int{Done: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, want %+v", got, want)
	}
}
