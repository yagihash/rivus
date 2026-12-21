package graphdb

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/sg"
)

// The rows of the built-in model say which functions of std call code of the program, and the calls of them are answered.
func TestRustStdImplicitFromBuiltinRows(t *testing.T) {
	t.Parallel()
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	rules := model.Merge(sets...)
	const drop = "<a::D as std::ops::Drop>::drop"
	const clone = "<a::P as std::clone::Clone>::clone"
	const from = "<a::High as std::convert::From<a::Low>>::from"
	prog := &sg.Program{ByID: map[string]*sg.Func{}}
	for _, id := range []string{drop, clone, from} {
		prog.ByID[id] = &sg.Func{ID: id, Blocks: []*sg.Block{{}}}
	}
	call := func(id string) *sg.Instr {
		fn := &sg.Func{ID: "a::caller", Prog: prog}
		return &sg.Instr{Callee: &ir.Callee{Kind: ir.CalleeStatic}, StaticID: ir.FuncID(id), Block: &sg.Block{Func: fn}}
	}
	for _, tc := range []struct {
		callee  string
		ids     []ir.FuncID
		unknown bool
		ok      bool
	}{
		{"std::mem::drop::<a::D>", []ir.FuncID{drop}, false, true},
		{"std::vec::from_elem::<a::P>", []ir.FuncID{clone}, false, true},
		{"std::vec::from_elem_global::<a::P>", []ir.FuncID{clone}, false, true},
		{"<std::result::Result<u32, a::High> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual", nil, true, true},
		{"<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:1:1: 1:2}> as std::iter::Iterator>::count", nil, true, true},
		{"<std::slice::Iter<'_, i32> as std::iter::Iterator>::fold::<i32, {closure@f.rs:1:1: 1:2}>", nil, true, true},
		{"<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:1:1: 1:2}> as std::iter::Iterator>::size_hint", nil, false, false},
		{"a::f", nil, false, false},
	} {
		ids, unknown, ok := rustStdImplicit(rules, call(tc.callee))
		if !reflect.DeepEqual(ids, tc.ids) || unknown != tc.unknown || ok != tc.ok {
			t.Errorf("%s: got %v %v %v, want %v %v %v", tc.callee, ids, unknown, ok, tc.ids, tc.unknown, tc.ok)
		}
	}
	if ids, unknown, ok := rustStdImplicit(nil, call("std::mem::drop::<a::D>")); ids != nil || unknown || ok {
		t.Errorf("without rules: got %v %v %v", ids, unknown, ok)
	}
}
