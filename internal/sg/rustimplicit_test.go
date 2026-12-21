package sg

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

func rustCall(prog *Program, id string) *Instr {
	fn := &Func{ID: "a::caller", Prog: prog}
	return &Instr{Callee: &ir.Callee{Kind: ir.CalleeStatic}, StaticID: ir.FuncID(id), Block: &Block{Func: fn}}
}

func rustProg(withBody ...string) *Program {
	p := &Program{ByID: map[string]*Func{}}
	for _, id := range withBody {
		f := &Func{ID: id, Pos: ir.Pos{File: "fixture.rs", Line: 1, Col: 1}, Blocks: []*Block{{}}}
		p.ByID[id] = f
		p.Funcs = append(p.Funcs, f)
	}
	return p
}

// rustImplicitCase is a call, and what its kind of function says that it calls.
type rustImplicitCase struct {
	name    string
	prog    *Program
	callee  string
	ids     []ir.FuncID
	unknown bool
	ok      bool
}

func checkRustImplicit(t *testing.T, f func(*Instr) ([]ir.FuncID, bool, bool), cases []rustImplicitCase) {
	t.Helper()
	for _, tc := range cases {
		ids, unknown, ok := f(rustCall(tc.prog, tc.callee))
		if !reflect.DeepEqual(ids, tc.ids) || unknown != tc.unknown || ok != tc.ok {
			t.Errorf("%s: got %v %v %v, want %v %v %v", tc.name, ids, unknown, ok, tc.ids, tc.unknown, tc.ok)
		}
	}
}

func TestRustTypeImplRunDrop(t *testing.T) {
	t.Parallel()
	drop := func(in *Instr) ([]ir.FuncID, bool, bool) {
		return RustTypeImplRun(in, "std::mem::drop", "std::ops::Drop", "drop")
	}
	checkRustImplicit(t, drop, []rustImplicitCase{
		{"drop calls the Drop impl", rustProg("<a::D as std::ops::Drop>::drop"), "std::mem::drop::<a::D>", []ir.FuncID{"<a::D as std::ops::Drop>::drop"}, false, true},
		{"a type with no Drop impl in the program", rustProg(), "std::mem::drop::<a::D>", nil, false, false},
		{"an impl written for the type's parameters is not sure which instance", rustProg("<a::D<T> as std::ops::Drop>::drop"), "std::mem::drop::<a::D<i64>>", nil, true, true},
		{"a call of something else", rustProg("<a::D as std::ops::Drop>::drop"), "a::f", nil, false, false},
	})
}

func TestRustTypeImplRunFromElem(t *testing.T) {
	t.Parallel()
	const clone = "<a::P as std::clone::Clone>::clone"
	for _, path := range []string{"std::vec::from_elem", "std::vec::from_elem_global"} {
		f := func(in *Instr) ([]ir.FuncID, bool, bool) {
			return RustTypeImplRun(in, path, "std::clone::Clone", "clone")
		}
		checkRustImplicit(t, f, []rustImplicitCase{
			{path + " clones with the Clone impl", rustProg(clone), path + "::<a::P>", []ir.FuncID{clone}, false, true},
			{"a type with no Clone impl in the program", rustProg(), path + "::<a::P>", nil, false, false},
			{"an impl written for the type's parameters is not sure which instance", rustProg("<a::P<T> as std::clone::Clone>::clone"), path + "::<a::P<i64>>", nil, true, true},
		})
	}
	// from_elem does not take from_elem_global
	f := func(in *Instr) ([]ir.FuncID, bool, bool) {
		return RustTypeImplRun(in, "std::vec::from_elem", "std::clone::Clone", "clone")
	}
	checkRustImplicit(t, f, []rustImplicitCase{
		{"from_elem_global is not from_elem", rustProg(clone), "std::vec::from_elem_global::<a::P>", nil, false, false},
	})
}

func TestRustErrorConversionRun(t *testing.T) {
	t.Parallel()
	const from = "<a::High as std::convert::From<a::Low>>::from"
	const call = "<std::result::Result<u32, a::High> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual"
	f := func(in *Instr) ([]ir.FuncID, bool, bool) {
		return RustErrorConversionRun(in, "std::ops::FromResidual", "from_residual", "std::convert::From", "from")
	}
	checkRustImplicit(t, f, []rustImplicitCase{
		{"the From impl of the program may be reached", rustProg(from), call, nil, true, true},
		{"an impl written for the type's parameters", rustProg("<a::High<T> as std::convert::From<a::Low>>::from"), "<std::result::Result<u32, a::High<i64>> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual", nil, true, true},
		{"no From impl in the program (a std conversion)", rustProg(), call, nil, false, false},
		{"the identity conversion", rustProg(from), "<std::result::Result<u32, a::Low> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual", nil, false, false},
		{"an Option has no conversion", rustProg(from), "<std::option::Option<u32> as std::ops::FromResidual<std::option::Option<!>>>::from_residual", nil, false, false},
		{"a call of something else", rustProg(from), "a::f", nil, false, false},
	})
}

func TestRustClosureRun(t *testing.T) {
	t.Parallel()
	const adapter = "<std::iter::Filter<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:10:25: 10:28}>, {closure@f.rs:15:30: 15:33}> as std::iter::Iterator>::"
	held := func(in *Instr) ([]ir.FuncID, bool, bool) {
		return RustClosureRun(in, "std::iter::Iterator", []string{"count", "collect", "fold", "try_find", "next_chunk"}, false)
	}
	checkRustImplicit(t, held, []rustImplicitCase{
		{"count runs the closures of its adapters", rustProg(), adapter + "count", nil, true, true},
		{"collect too", rustProg(), adapter + "collect::<std::vec::Vec<i32>>", nil, true, true},
		{"filter only builds an adapter", rustProg(), "<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:10:25: 10:28}> as std::iter::Iterator>::filter::<{closure@f.rs:15:30: 15:33}>", nil, false, false},
		{"size_hint reads no element", rustProg(), adapter + "size_hint", nil, false, false},
		{"try_find runs the closure (nightly)", rustProg(), adapter + "try_find::<{closure@f.rs:27:28: 27:36}, std::option::Option<bool>>", nil, true, true},
		{"next_chunk pulls elements (nightly)", rustProg(), adapter + "next_chunk::<2>", nil, true, true},
		{"DoubleEndedIterator methods are not read (next_back)", rustProg(), "<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:10:25: 10:28}> as std::iter::DoubleEndedIterator>::next_back", nil, false, false},
		{"an iterator that holds no closure", rustProg(), "<std::slice::Iter<'_, i32> as std::iter::Iterator>::count", nil, false, false},
		{"a call of something else", rustProg(), "a::f", nil, false, false},
	})
	given := func(in *Instr) ([]ir.FuncID, bool, bool) {
		return RustClosureRun(in, "std::iter::Iterator", []string{"fold"}, true)
	}
	checkRustImplicit(t, given, []rustImplicitCase{
		{"fold calls its closure", rustProg(), "<std::slice::Iter<'_, i32> as std::iter::Iterator>::fold::<i32, {closure@f.rs:27:28: 27:36}>", nil, true, true},
		{"fold with no closure given", rustProg(), "<std::slice::Iter<'_, i32> as std::iter::Iterator>::fold::<i32, fn(i32)>", nil, false, false},
		{"another method", rustProg(), "<std::slice::Iter<'_, i32> as std::iter::Iterator>::map::<i32, {closure@f.rs:27:28: 27:36}>", nil, false, false},
	})
}
