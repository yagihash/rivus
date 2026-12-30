package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The value of a package variable has no type of its own: holdsInterface goes by the type the program declares for it,
// through an alias too.
func TestHoldsInterfaceByTheDeclaredTypeOfAGlobal(t *testing.T) {
	prog, err := sg.Build(ir.MemSource(&ir.Program{
		Globals:     []ir.Global{{Name: "p.iface", Type: "*any"}, {Name: "p.aliased", Type: "*p.A"}, {Name: "p.num", Type: "*int"}},
		TypeAliases: []ir.TypeAlias{{Name: "p.A", Target: "any"}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	s := &state{eng: &Engine{prog: prog}}
	for name, want := range map[string]bool{"p.iface": true, "p.aliased": true, "p.num": false} {
		if got := s.holdsInterface(prog.Global(name)); got != want {
			t.Errorf("holdsInterface(%s) = %v, want %v", name, got, want)
		}
	}
}
