package model

import (
	"strings"
	"testing"
)

// `result.0` and `result.Some.0.1` name a field of the result; the other forms that were read before are read as before.
func TestParseDestResultField(t *testing.T) {
	good := map[string]Selector{
		"result.0":        {Kind: SelResult, Field: "0"},
		"result.Some.0.0": {Kind: SelResult, Field: "Some.0/0"},
		"result.Some.0.1": {Kind: SelResult, Field: "Some.0/1"},
		"result1.Ok.0.12": {Kind: SelResult, Index: 1, Field: "Ok.0/12"},
		"result":          {Kind: SelResult},
		"result[]":        {Kind: SelResult, Cell: "[]"},
		"arg0.content":    {Kind: SelArg, Content: true},
		"recv[k]":         {Kind: SelRecv, Cell: "[k]"},
		"arg0[arg1]":      {Kind: SelArg, Cell: "[]", KeyArg: 2},
	}
	for in, want := range good {
		if got, err := ParseDest(in); err != nil || got != want {
			t.Errorf("ParseDest(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"result.", "result.01", "result.x", "result.Some", "result.Some.x", "results.0", "result.content", "result.0.", "result..0", "recv.0", "arg0.0"} {
		if got, err := ParseDest(in); err == nil {
			t.Errorf("ParseDest(%q) = %+v", in, got)
		}
	}
	// a source, a call row's selector and the like do not take a field
	for _, in := range []string{"result.0", "arg0.0", "recv.0"} {
		if _, err := ParseSource(in); err == nil {
			t.Errorf("ParseSource(%q) succeeded", in)
		}
		if _, err := ParseSelector(in); err == nil {
			t.Errorf("ParseSelector(%q) succeeded", in)
		}
	}
}

// alias and keep_shape say how the whole result is made, so they refuse a field
func TestFlowFieldRefusedWithAliasOrKeepShape(t *testing.T) {
	for _, flag := range []string{"alias: true", "keep_shape: true"} {
		src := "self_first: true\npropagators:\n  - symbol: a.F\n    flows: [{from: arg0, to: result.0, " + flag + "}]\n"
		if _, err := Parse(strings.NewReader(src), "t"); err == nil {
			t.Errorf("%s with a field of the result was accepted", flag)
		}
	}
	src := "propagators:\n  - symbol: a.F\n    flows: [{from: arg0, to: result.Some.0.1}]\n"
	if _, err := Parse(strings.NewReader(src), "t"); err != nil {
		t.Errorf("a flow to a field of the result: %v", err)
	}
}
