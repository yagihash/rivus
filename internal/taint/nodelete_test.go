package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A read of a map traced to allocs with no delete keeps its cells; one that may be of a deleted map, or is not traced, does not.
func TestMayBeDeletedMap(t *testing.T) {
	alloc := func(elem int) *sg.Value {
		return &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpAlloc, IR: &sg.InstrInfo{Elem: elem}}}
	}
	phi := func(args ...*sg.Value) *sg.Value {
		return &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: sg.OpPhi, Args: args}}
	}
	check := func(v *sg.Value) bool { return mayBeDeletedMap(v, map[*sg.Value]bool{}) }
	if check(alloc(0)) {
		t.Error("a map with no delete keeps its cells")
	}
	if !check(alloc(1)) {
		t.Error("a map with a delete may lose a key")
	}
	if !check(phi(alloc(0), alloc(1))) {
		t.Error("a phi of a deleted map may be one")
	}
	if check(phi(alloc(0), alloc(0))) {
		t.Error("a phi of maps with no delete keeps its cells")
	}
	if !check(&sg.Value{Kind: sg.KParam}) {
		t.Error("a value that is not traced may be deleted")
	}
}
