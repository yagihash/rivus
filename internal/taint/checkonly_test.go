package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// A function that only checks the characters it is given (validRune: it gives nothing back, writes nothing, and what it
// calls gives a number or a bool) does not take a character out, so the function that hands it characters does not carry
// one out either. One that hands a character to a sink does (testdata/go/cases/numrune).
func TestPassesCharOnLeavesOutChecks(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/numrune/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	eng := prog.engine(prog.sites(rules), rules, DefaultOptions())
	got := map[string]bool{}
	for _, fn := range eng.prog.Funcs {
		for _, name := range []string{"numrune.Validate", "numrune.Leak"} {
			if strings.HasSuffix(fn.ID, name) {
				got[name] = (&state{fn: fn}).passesCharOn()
			}
		}
	}
	if len(got) != 2 {
		t.Fatalf("functions not found: %v", got)
	}
	if got["numrune.Validate"] {
		t.Errorf("Validate hands characters to a check only, but passesCharOn says it takes one out")
	}
	if !got["numrune.Leak"] {
		t.Errorf("Leak hands a character to a function that sinks it, but passesCharOn says it does not")
	}
}

// A dependency's function that takes a number and writes a global is not a check; one that only reads is.
func TestDepWritesNothing(t *testing.T) {
	fn := func(ops ...ir.Op) *sg.Func {
		b := &sg.Block{}
		for _, op := range ops {
			b.Instrs = append(b.Instrs, &sg.Instr{Op: op})
		}
		return &sg.Func{Dep: true, Blocks: []*sg.Block{b}}
	}
	if !depWritesNothing(fn(ir.OpGlobalLoad, ir.OpIndexLoad, ir.OpBinop), 0, map[*sg.Func]bool{}) {
		t.Error("a body that only reads writes nothing")
	}
	for _, op := range []ir.Op{ir.OpGlobalStore, ir.OpFieldStore, ir.OpIndexStore, ir.OpStore, ir.OpMakeClosure} {
		if depWritesNothing(fn(ir.OpGlobalLoad, op), 0, map[*sg.Func]bool{}) {
			t.Errorf("a body with %s writes", op)
		}
	}
}
