package model

import (
	"strings"
	"testing"
)

func parseCalls(t *testing.T, text string) (*RuleSet, error) {
	t.Helper()
	return Parse(strings.NewReader(text), "test.yaml")
}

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

func TestCallsRowErrors(t *testing.T) {
	cases := map[string]string{
		"no fn":                                "propagators:\n  - symbol: a.B\n    calls: [{with: [recv]}]\n",
		"fn is a result":                       "propagators:\n  - symbol: a.B\n    calls: [{fn: result0}]\n",
		"fn is all args":                       "propagators:\n  - symbol: a.B\n    calls: [{fn: args}]\n",
		"bad with":                             "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [nope]}]\n",
		"with is a result":                     "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [result0]}]\n",
		"bad ret":                              "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [recv], ret: nope}]\n",
		"bad throw":                            "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [recv], throw: nope}]\n",
		"bad mode":                             "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, mode: later}]\n",
		"negative writes":                      "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, writes: {-1: recv}}]\n",
		"ret without with":                     "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, ret: result0}]\n",
		"unknown key in a row":                 "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, feed: []}]\n",
		"pure with flows":                      "propagators:\n  - symbol: a.B\n    pure: true\n    flows: [{from: recv, to: result}]\n    calls: [{fn: arg0}]\n",
		"flows_unless_body with numeric_flows": "propagators:\n  - symbol: a.B\n    flows: [{from: recv, to: result}]\n    flows_unless_body: true\n    numeric_flows: [{from: arg0, to: result}]\n",
		"flows_unless_body with calls":         "propagators:\n  - symbol: a.B\n    flows: [{from: recv, to: result}]\n    flows_unless_body: true\n    calls: [{fn: arg0}]\n",
		"flows_unless_body with pure":          "propagators:\n  - symbol: a.B\n    pure: true\n    flows_unless_body: true\n",
		"flows_unless_body with reorders":      "propagators:\n  - symbol: a.B\n    flows: [{from: recv, to: result}]\n    flows_unless_body: true\n    reorders: true\n",
		"flows_unless_body with boundary":      "propagators:\n  - symbol: a.B\n    flows: [{from: recv, to: result}]\n    flows_unless_body: true\n    boundary: stored_data\n",
		"fn and method":                        "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, method: write}]\n",
		"method is not a name":                 "propagators:\n  - symbol: a.B\n    calls: [{method: \"a b\"}]\n",
		"ret cell of a result":                 "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [recv], ret: \"result0[]\"}]\n",
		"ret cell of args":                     "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [recv], ret: \"args[]\"}]\n",
		"ret cell, bad index":                  "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [recv], ret: \"arg01[]\"}]\n",
		"method with ret":                      "propagators:\n  - symbol: a.B\n    calls: [{method: write, with: [arg1], ret: result0}]\n",
		"on without method":                    "propagators:\n  - symbol: a.B\n    calls: [{on: arg0, fn: arg1}]\n",
		"on with a major wildcard":             "propagators:\n  - symbol: a.com/x/v*.B\n    calls: [{on: arg0, method: m}]\n",
		"on is a result":                       "propagators:\n  - symbol: a.B\n    calls: [{on: result0, method: m}]\n",
		"on is all args":                       "propagators:\n  - symbol: a.B\n    calls: [{on: args, method: m}]\n",
		"on with ret":                          "propagators:\n  - symbol: a.B\n    calls: [{on: arg0, method: m, ret: result0}]\n",
		"on with mode":                         "propagators:\n  - symbol: a.B\n    calls: [{on: arg0, method: m, mode: go}]\n",
		"Self without on":                      "propagators:\n  - symbol: a.B\n    calls: [{method: \"visit{Self}\"}]\n",
		"suffix without Self":                  "propagators:\n  - symbol: a.B\n    calls: [{on: arg0, method: visit, self_strip_suffix: Impl}]\n",
		"another placeholder":                  "propagators:\n  - symbol: a.B\n    calls: [{on: arg0, method: \"visit{Name}\"}]\n",
	}
	for name, text := range cases {
		if _, err := parseCalls(t, text); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, ret := range []string{"recv[]", "recv[k]", "arg2[]", "arg1[k]"} {
		if _, err := parseCalls(t, "propagators:\n  - symbol: a.B\n    calls: [{fn: arg0, with: [recv], ret: \""+ret+"\"}]\n"); err != nil {
			t.Errorf("ret %s: %v", ret, err)
		}
	}
	// ret without with is fine when flows say where the result comes from
	if _, err := parseCalls(t, "propagators:\n  - symbol: a.B\n    flows: [{from: recv, to: result0}]\n    calls: [{fn: arg0, ret: result0}]\n"); err != nil {
		t.Errorf("ret with flows: %v", err)
	}
}

func TestCallsRowOnAnOperand(t *testing.T) {
	rs, err := parseCalls(t, "propagators:\n  - symbol: a.B\n    calls: [{on: arg0, method: \"visit{Self}\", self_strip_suffix: Impl, with: [recv]}]\n")
	if err != nil {
		t.Fatal(err)
	}
	c := rs.Propagators[0].Calls[0]
	if c.On != "arg0" || c.Method != "visit"+SelfPlaceholder || c.SelfStripSuffix != "Impl" {
		t.Errorf("row: %+v", c)
	}
}

func TestCallsRowWithAMethod(t *testing.T) {
	rs, err := parseCalls(t, "propagators:\n  - symbol: std::io::Write::write_all\n    flows: [{from: arg1, to: arg0}]\n    calls: [{method: write, with: [arg1]}]\n")
	if err != nil {
		t.Fatal(err)
	}
	c := rs.Propagators[0].Calls[0]
	if c.Method != "write" || c.Fn != "" || len(c.With) != 1 || c.With[0] != "arg1" {
		t.Errorf("row: %+v", c)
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

// checked_by says that a cell holds the row (not a harness): cell, or nothing, and the same on all the rows of a function.
func TestCallsCheckedBy(t *testing.T) {
	rs, err := parseCalls(t, "propagators:\n  - symbol: example.com/lib.Subscribe\n    calls: [{fn: arg0, checked_by: cell}, {fn: arg1, checked_by: cell}]\n  - symbol: a.Once\n    calls: [{fn: arg0}]\n")
	if err != nil {
		t.Fatal(err)
	}
	if !rs.Propagators[0].CallsCheckedByCell() || rs.Propagators[1].CallsCheckedByCell() {
		t.Errorf("checked_by was not read: %+v", rs.Propagators)
	}
	for _, bad := range []string{
		"propagators:\n  - symbol: a.F\n    calls: [{fn: arg0, checked_by: harness}]\n",
		"propagators:\n  - symbol: a.F\n    calls: [{fn: arg0, checked_by: cell}, {fn: arg1}]\n",
	} {
		if _, err := parseCalls(t, bad); err == nil || !strings.Contains(err.Error(), "checked_by") {
			t.Errorf("want a checked_by error for %q: %v", bad, err)
		}
	}
}
