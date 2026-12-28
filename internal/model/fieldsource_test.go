package model

import "testing"

func TestParseSourceField(t *testing.T) {
	for _, c := range []struct {
		in, kind    string
		index       int
		field, part string
		bad         bool
	}{
		{in: "arg0.URL", kind: SelArg, field: "URL"},
		{in: "arg1.a.b", kind: SelArg, index: 1, field: "a/b"},
		{in: "recv.Addr", kind: SelRecv, field: "Addr"},
		{in: `arg0."value"`, kind: SelArg, field: "value"},
		{in: "arg0.value", kind: SelArg, part: "value"},
		{in: "recv.wrapped", kind: SelRecv, part: "wrapped"},
		{in: "result.URL", bad: true},
		{in: "args.URL", bad: true},
		{in: "arg0.URL.value", bad: true},
		{in: "arg0.URL[]", bad: true},
	} {
		sel, err := ParseSource(c.in)
		if c.bad != (err != nil) {
			t.Errorf("%s: err %v, want bad %v", c.in, err, c.bad)
			continue
		}
		if !c.bad && (sel.Kind != c.kind || sel.Index != c.index || sel.Field != c.field || sel.Part != c.part) {
			t.Errorf("%s: %+v", c.in, sel)
		}
	}
}

// A field of the source goes with a plain flow: every other key of a flow reads or moves the whole argument.
func TestFieldSourceWithFlowKeys(t *testing.T) {
	if err := validateFlows([]Flow{{From: "arg0.URL", To: "result"}}, "m"); err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]Flow{
		"alias":                {Alias: true},
		"keep_shape":           {KeepShape: true},
		"same_shape":           {SameShape: true},
		"same_shape_if_target": {SameShapeIfTarget: true, To: "arg1"},
		"channel":              {Channel: true},
		"bare":                 {Bare: true},
		"through_pointer":      {ThroughPointer: true},
		"error_operands":       {ErrorOperands: ErrorOperandsBare},
	} {
		f.From = "arg0.URL"
		if f.To == "" {
			f.To = "result"
		}
		if err := validateFlows([]Flow{f}, "m"); err == nil {
			t.Errorf("%s: a flow from a field is accepted with it", name)
		}
	}
}
