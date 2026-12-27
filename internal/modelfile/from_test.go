package modelfile

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A flow from a field of the receiver or of an argument makes the flow that the current form makes of the same text,
// into every kind of destination, and a quoted name is the bare name there.
func TestRuleSetOfAFlowFromAField(t *testing.T) {
	for _, from := range []struct{ written, current string }{
		{"recv.label", "recv.label"}, {"arg0.label", "arg0.label"}, {"arg2.label", "arg2.label"},
		{`recv."label"`, "recv.label"}, {`recv."yield"`, "recv.yield"}, {`arg0."return"`, "arg0.return"},
		// the two parts that a name alone already says
		{"recv.value", "recv.value"}, {`recv."value"`, "recv.value"}, {`arg0."wrapped"`, "arg0.wrapped"},
		// a field that no code has is not a mistake that a model file can be told of
		{"recv.noSuchField", "recv.noSuchField"},
	} {
		for _, to := range []string{"result", "result1", "arg1", "recv"} {
			t.Run(from.written+" to "+to, func(t *testing.T) {
				same(t, userModel(fmt.Sprintf("entries:\n- function: a.F\n  moves: [{from: '%s', to: %s}]\n", from.written, to)),
					fmt.Sprintf("ruleset: a/b\npropagators: [{symbol: a.F, flows: [{from: %s, to: %s}]}]\n", from.current, to))
			})
		}
	}
}

// In a model file of Rust the receiver is arg0, and so is the field of it.
func TestRuleSetOfAFlowFromAFieldOfSelf(t *testing.T) {
	c := codeCase{"m.yaml", "model: a/b\nlanguage: rust\nentries:\n- function: a::F\n  moves: [{from: recv.label, to: result}]\n"}
	rs, err := lower(t, c, "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []model.Flow{{From: "arg0.label", To: "result"}}; len(rs.Propagators) != 1 || !reflect.DeepEqual(rs.Propagators[0].Flows, want) {
		t.Errorf("got %+v, want one propagator with %+v", rs.Propagators, want)
	}
}

// The flow keeps its source when a check covers it, and in the analysis of numbers.
func TestFlowFromAFieldWithACheckAndOfNumbers(t *testing.T) {
	rs, err := lower(t, userModel("entries:\n- function: a.F\n  moves: [{from: recv.label, to: result}]\n"+
		"  adds_check: [{label: checked.for_every_rule, at: result}]\n"+
		"- function: a.G\n  moves: none\n  numeric_moves: [{from: recv.label, to: result}, {from: 'arg0.\"return\"', to: result}]\n"), "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []model.Flow{{From: "recv.label", To: "result"}}
	if len(rs.Sanitizers) != 1 || !reflect.DeepEqual(rs.Sanitizers[0].Flows, want) {
		t.Errorf("sanitizers: got %+v, want the flows %+v", rs.Sanitizers, want)
	}
	var numeric []model.Flow
	for _, p := range rs.Propagators {
		numeric = append(numeric, p.NumericFlows...)
	}
	if want := []model.Flow{{From: "recv.label", To: "result"}, {From: "arg0.return", To: "result"}}; !reflect.DeepEqual(numeric, want) {
		t.Errorf("numeric flows: got %+v, want %+v", numeric, want)
	}
}

// What the analysis has no source for is refused, and so are the keys that do not go with a part.
func TestFlowFromAFieldRefused(t *testing.T) {
	const one = "a flow starts from one field"
	for _, c := range []struct {
		from, keys string
		code       Code
		says       string
	}{
		{"args.label", "", CodePositionUnimplemented, one},
		{"result.label", "", CodePositionUnimplemented, one},
		{"varargs.label", "", CodePositionUnimplemented, one},
		{"recv.a.b", "", CodePositionUnimplemented, one},
		{"recv.label[]", "", CodePositionUnimplemented, one},
		{"recv[].label", "", CodePositionUnimplemented, one},
		{"recv.label.value", "", CodePositionUnimplemented, one},
		{"recv.value.label", "", CodePositionUnimplemented, one},
		{"recv.label.content", "", CodePositionUnimplemented, one},
		{`recv."content"`, "", CodePositionUnimplemented, one},
		{"recv.Some", "", CodePositionUnimplemented, one},
		{"arg0.Ok", "", CodePositionUnimplemented, one},
		{"arg0.0", "", CodePositionUnimplemented, one},
		{"recv.label", ", keep_shape: true", CodeKeyConflict, "a named part"},
		{"recv.label", ", bare: true", CodeKeyConflict, "bare"},
		{"arg0.label", ", alias: true", CodeKeyConflict, "a named part"},
	} {
		got := loadText(t, userModel(fmt.Sprintf("entries:\n- function: a.F\n  moves: [{from: '%s', to: result%s}]\n", c.from, c.keys)))
		if !strings.Contains(got, "m.yaml:5: "+string(c.code)) || !strings.Contains(got, c.says) {
			t.Errorf("from %s%s: got %q, want %s with %q", c.from, c.keys, got, c.code, c.says)
		}
	}
}
