package model

import (
	"testing"
)

// A row of calls is read, and a row that returns something has what stands for it when the function that is
// called cannot be told.
func TestCallsRowsAreReadAndDerive(t *testing.T) {
	calls := func(rows ...CallRow) []CallRow { return rows }
	rs := built(t, "test.yaml", RuleSet{Propagators: []Propagator{
		{Symbol: "a.Map", Calls: calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "result0", Throw: "result1", Writes: map[int]string{0: "arg1"}})},
		{Symbol: "a.Once", Calls: calls(CallRow{Fn: "arg0"})},
		{Symbol: "a.Go", Pure: true, Calls: calls(CallRow{Fn: "arg0", Mode: "go"})},
		{Symbol: "a.GoRet", Calls: calls(CallRow{Fn: "arg0", Ret: "result", Mode: "go"})},
		{Symbol: "a.Err", Flows: []Flow{{From: "recv", To: "result0"}}, Calls: calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "result0"})},
	}})
	m := rs.Propagators[0]
	d := m.DerivedFlows(0)
	if len(d) != 1 || d[0].From != "recv" || d[0].To != "result0" || d[0].Assumed == "" {
		t.Errorf("derived flows of the row: %+v", d)
	}
	if got := rs.Propagators[1].DerivedFlows(0); len(got) != 0 {
		t.Errorf("a row without ret carries nothing: %+v", got)
	}
	if got := rs.Propagators[2].DerivedFlows(0); len(got) != 0 {
		t.Errorf("a callback that runs on its own has no result: %+v", got)
	}
	if got := rs.Propagators[3].DerivedFlows(0); len(got) != 0 {
		t.Errorf("a callback that runs on its own, with a ret, carries nothing when it is not known: %+v", got)
	}
	r := Merge(rs)
	if !r.Calls["a.Map"] || r.Calls["a.Nothing"] {
		t.Errorf("Calls index: %v", r.Calls)
	}
}

// A row with on, and one with a method, are in the index of calls; a method row has no derived flows.
func TestCallsRowsOnAnOperandAndWithAMethodAreIndexed(t *testing.T) {
	rs := built(t, "test.yaml", RuleSet{Propagators: []Propagator{
		{Symbol: "a.B", Calls: []CallRow{{On: "arg0", Method: "visit" + SelfPlaceholder, SelfStripSuffix: "Impl", With: WithList{"recv"}}}},
		{Symbol: "std::io::Write::write_all", Flows: []Flow{{From: "arg1", To: "arg0"}}, Calls: []CallRow{{Method: "write", With: WithList{"arg1"}}}},
	}})
	r := Merge(rs)
	if !r.Calls["a.B"] {
		t.Errorf("the symbol of a row with on is in the index of calls")
	}
	if got := rs.Propagators[1].DerivedFlows(0); len(got) != 0 {
		t.Errorf("a row with a method has no derived flows: %+v", got)
	}
	if !r.Calls["std::io::Write::write_all"] {
		t.Errorf("the symbol of a row with a method is in the index of calls")
	}
}
