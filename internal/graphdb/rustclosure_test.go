package graphdb

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

func closureProg() *sg.Program {
	p := &sg.Program{ByID: map[string]*sg.Func{}}
	for i, at := range []ir.Pos{{File: "fixture.rs", Line: 10, Col: 25}, {File: "fixture.rs", Line: 15, Col: 30}} {
		f := &sg.Func{ID: "a::f::{closure#" + string(rune('0'+i)) + "}", Pos: at}
		p.ByID[f.ID] = f
		p.Funcs = append(p.Funcs, f)
	}
	return p
}

func TestRustAdapterClosures(t *testing.T) {
	t.Parallel()
	checkRustImplicit(t, rustAdapterClosures, []rustImplicitCase{
		{"an adapter's method calls the closures of its type", closureProg(),
			"<std::iter::Filter<std::iter::Map<std::slice::Iter<'_, i32>, {closure@fixture.rs:10:25: 10:28}>, {closure@fixture.rs:15:30: 15:33}> as std::iter::Iterator>::count",
			[]ir.FuncID{"a::f::{closure#0}", "a::f::{closure#1}"}, false, true},
		{"an adapter's method that only builds another adapter runs nothing", closureProg(),
			"<std::iter::Map<std::slice::Iter<'_, i32>, {closure@fixture.rs:10:25: 10:28}> as std::iter::Iterator>::filter::<{closure@fixture.rs:15:30: 15:33}>", nil, false, false},
		{"a closure that the program does not have", closureProg(),
			"<std::iter::Map<std::slice::Iter<'_, i32>, {closure@fixture.rs:99:1: 99:4}> as std::iter::Iterator>::count", nil, false, false},
		{"a closure that is only an argument of the method is not the receiver's", closureProg(),
			"<std::slice::Iter<'_, i32> as std::iter::Iterator>::fold::<i32, {closure@fixture.rs:10:25: 10:28}>", nil, false, false},
	})
}

func TestClosurePlaces(t *testing.T) {
	t.Parallel()
	got := closurePlaces("Filter<Map<Iter<'_, i32>, {closure@fixture.rs:10:25: 10:28}>, {closure@src/lib.rs:15:30: 15:33}>")
	if want := []string{"fixture.rs:10:25", "src/lib.rs:15:30"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
