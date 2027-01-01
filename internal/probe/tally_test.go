package probe

import (
	"reflect"
	"testing"
)

// The flows of a function that no row names, and of one that was cut, are not among the flows by verdict.
func TestTallyCountsApart(t *testing.T) {
	entries := []Entry{{From: "arg0", To: "result0", Verdict: NotInRow}}
	got := TallyOf([]PackageReport{{Outcome: Done, Report: &Report{Funcs: []FuncReport{
		{Symbol: "p.Rowed", Entries: entries},
		{Symbol: "p.Unrowed", NoRow: true, Entries: entries},
		{Symbol: "p.Cut", Cut: true, Entries: entries},
	}}}})
	want := Tally{Flows: map[Verdict]int{NotInRow: 1}, Cut: map[Outcome]int{Done: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, want %+v", got, want)
	}
}
