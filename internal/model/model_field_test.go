package model

import (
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
	for _, in := range []string{"result.", "result.01", "results.0", "result.content", "result.0.", "result..0", "recv.0", "arg0.0"} {
		if got, err := ParseDest(in); err == nil {
			t.Errorf("ParseDest(%q) = %+v", in, got)
		}
	}
	// a call row's selector takes no field, and the source of a flow only a named one of recv or argN (parseNamedField)
	for _, in := range []string{"result.0", "arg0.0", "recv.0"} {
		if _, err := ParseSelector(in); err == nil {
			t.Errorf("ParseSelector(%q) succeeded", in)
		}
	}
	if _, err := ParseSource("result.0"); err == nil {
		t.Error(`ParseSource("result.0") succeeded`)
	}
}

// A part is a name after recv, argN, result or result[]; a source takes one of recv or argN only; the other forms are refused as before.
func TestParseNamedPart(t *testing.T) {
	dests := map[string]Selector{
		"recv.value":     {Kind: SelRecv, Part: "value"},
		"arg1.wrapped":   {Kind: SelArg, Index: 1, Part: "wrapped"},
		"result.value":   {Kind: SelResult, Part: "value"},
		"result[].value": {Kind: SelResult, Cell: "[]", Part: "value"},
		"recv.content":   {Kind: SelRecv, Content: true},
	}
	for in, want := range dests {
		if got, err := ParseDest(in); err != nil || got != want {
			t.Errorf("ParseDest(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"args.value", "results.value", "result.0.value", "result.Some.0.value", "recv.1a", "arg0[arg1].value", "x.value"} {
		if got, err := ParseDest(in); err == nil {
			t.Errorf("ParseDest(%q) = %+v", in, got)
		}
	}
	srcs := map[string]Selector{"recv.value": {Kind: SelRecv, Part: "value"}, "arg0.value": {Kind: SelArg, Part: "value"}}
	for in, want := range srcs {
		if got, err := ParseSource(in); err != nil || got != want {
			t.Errorf("ParseSource(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"result.value", "args.value", "recv.content", "recv[].value"} {
		if got, err := ParseSource(in); err == nil {
			t.Errorf("ParseSource(%q) = %+v", in, got)
		}
	}
	if _, err := ParseSelector("recv.value"); err == nil {
		t.Error("ParseSelector takes a part")
	}
}

// A destination names a field of one result, of recv or of argN, then more fields; a name of a part is a field when it is
// quoted. A numbered field of a result has no names.
func TestParseDestNamedField(t *testing.T) {
	for in, want := range map[string]Selector{
		"result.URL":          {Kind: SelResult, Field: "URL"},
		"result1.In.URL":      {Kind: SelResult, Index: 1, Field: "In/URL"},
		`result0."value"`:     {Kind: SelResult, Field: "value"},
		"result.Err":          {Kind: SelResult, Field: "Err"},
		"arg1.URL":            {Kind: SelArg, Index: 1, Field: "URL"},
		"recv.a.b":            {Kind: SelRecv, Field: "a/b"},
		"result.Some.0.1":     {Kind: SelResult, Field: "Some.0/1"},
		"arg0.Ok.\"wrapped\"": {Kind: SelArg, Field: "Ok/wrapped"},
	} {
		got, err := ParseDest(in)
		if err != nil || got != want {
			t.Errorf("ParseDest(%q) = %+v, %v; want %+v", in, got, err, want)
		}
		if named := want.Field != "Some.0/1"; (got.FieldPath() != nil) != named {
			t.Errorf("%q: FieldPath() = %q", in, got.FieldPath())
		}
	}
	for _, in := range []string{"results.URL", "args.URL", "result.0.URL", "result.URL.0", "result.URL.content", "result.URL.value", "result.URL[]", "arg0.URL.content"} {
		if got, err := ParseDest(in); err == nil {
			t.Errorf("ParseDest(%q) = %+v", in, got)
		}
	}
}
