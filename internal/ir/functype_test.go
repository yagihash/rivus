package ir

import (
	"bytes"
	"reflect"
	"testing"
)

// The types of the functions used as values, and the static type of a called value, go through the stream.
func TestFuncTypeRoundTrip(t *testing.T) {
	p := &Program{
		Funcs: []*Func{{
			ID:     "f",
			Locals: []Local{{Class: ClassFunc}, {Class: ClassOther}},
			Blocks: []Block{{
				Instrs: []Instr{
					{Op: OpMakeClosure, Dsts: []LocalID{0}, Func: "g"},
					{Op: OpCall, Dsts: []LocalID{1}, Args: []LocalID{0}, Callee: &Callee{Kind: CalleeValue, FuncType: "int Function(int)"}},
				},
				Term: Term{Kind: TermReturn},
			}},
			Roots: []BlockID{0},
		}, {ID: "g", Blocks: []Block{{Term: Term{Kind: TermReturn}}}, Roots: []BlockID{0}}},
		FuncTypes: []FuncType{{ID: "String Function(String)", Funcs: []FuncID{"g"}, NotSubtypeOf: []string{"int Function(int)"}}},
	}
	var buf bytes.Buffer
	if err := Write(&buf, p); err != nil {
		t.Fatal(err)
	}
	got, err := Read(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.FuncTypes, p.FuncTypes) {
		t.Errorf("FuncTypes: got %+v, want %+v", got.FuncTypes, p.FuncTypes)
	}
	if c := got.Funcs[0].Blocks[0].Instrs[1].Callee; c.FuncType != "int Function(int)" {
		t.Errorf("Callee.FuncType: got %q", c.FuncType)
	}
}
