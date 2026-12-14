package graphdb

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

func rustCall(prog *sg.Program, id string) *sg.Instr {
	fn := &sg.Func{ID: "a::caller", Prog: prog}
	return &sg.Instr{Callee: &ir.Callee{Kind: ir.CalleeStatic}, StaticID: ir.FuncID(id), Block: &sg.Block{Func: fn}}
}

func rustProg(withBody ...string) *sg.Program {
	p := &sg.Program{ByID: map[string]*sg.Func{}}
	for _, id := range withBody {
		f := &sg.Func{ID: id, Pos: ir.Pos{File: "fixture.rs", Line: 1, Col: 1}, Blocks: []*sg.Block{{}}}
		p.ByID[id] = f
		p.Funcs = append(p.Funcs, f)
	}
	return p
}

// rustImplicitCase is a call, and what its kind of function says that it calls.
type rustImplicitCase struct {
	name    string
	prog    *sg.Program
	callee  string
	ids     []ir.FuncID
	unknown bool
	ok      bool
}

func checkRustImplicit(t *testing.T, f func(*sg.Instr) ([]ir.FuncID, bool, bool), cases []rustImplicitCase) {
	t.Helper()
	for _, tc := range cases {
		ids, unknown, ok := f(rustCall(tc.prog, tc.callee))
		if !reflect.DeepEqual(ids, tc.ids) || unknown != tc.unknown || ok != tc.ok {
			t.Errorf("%s: got %v %v %v, want %v %v %v", tc.name, ids, unknown, ok, tc.ids, tc.unknown, tc.ok)
		}
	}
}

func TestRustMemDrop(t *testing.T) {
	t.Parallel()
	checkRustImplicit(t, rustMemDrop, []rustImplicitCase{
		{"drop calls the Drop impl", rustProg("<a::D as std::ops::Drop>::drop"), "std::mem::drop::<a::D>", []ir.FuncID{"<a::D as std::ops::Drop>::drop"}, false, true},
		{"a type with no Drop impl in the program", rustProg(), "std::mem::drop::<a::D>", nil, false, false},
		{"an impl written for the type's parameters is not sure which instance", rustProg("<a::D<T> as std::ops::Drop>::drop"), "std::mem::drop::<a::D<i64>>", nil, true, true},
		{"a call of something else", rustProg("<a::D as std::ops::Drop>::drop"), "a::f", nil, false, false},
	})
}

func TestRustVecFromElem(t *testing.T) {
	t.Parallel()
	const clone = "<a::P as std::clone::Clone>::clone"
	checkRustImplicit(t, rustVecFromElem, []rustImplicitCase{
		{"from_elem clones with the Clone impl", rustProg(clone), "std::vec::from_elem::<a::P>", []ir.FuncID{clone}, false, true},
		{"from_elem_global is the same", rustProg(clone), "std::vec::from_elem_global::<a::P>", []ir.FuncID{clone}, false, true},
		{"a type with no Clone impl in the program", rustProg(), "std::vec::from_elem::<a::P>", nil, false, false},
		{"an impl written for the type's parameters is not sure which instance", rustProg("<a::P<T> as std::clone::Clone>::clone"), "std::vec::from_elem::<a::P<i64>>", nil, true, true},
		{"a call of something else", rustProg(clone), "a::f", nil, false, false},
	})
}
