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

// A builtin that writes, a call of a function with no body that is given something it can write into, and an instruction that
// is not supported are writes; a builtin that reads (len), and a call with no body that is given numbers only, are not.
func TestDepWritesNothingCalls(t *testing.T) {
	call := func(callee string, classes ...ir.TypeClass) *sg.Instr {
		in := &sg.Instr{Op: ir.OpCall, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: callee}}
		for _, c := range classes {
			in.Args = append(in.Args, &sg.Value{Class: c})
		}
		return in
	}
	body := func(ins ...*sg.Instr) *sg.Func {
		return &sg.Func{Dep: true, Blocks: []*sg.Block{{Instrs: ins}}}
	}
	cases := []struct {
		name string
		in   *sg.Instr
		want bool
	}{
		{"len", call("builtin.len", ir.ClassPointer), true},
		{"copy", call("builtin.copy", ir.ClassPointer, ir.ClassPointer), false},
		{"append", call("builtin.append", ir.ClassPointer, ir.ClassNumber), false},
		{"delete", call("builtin.delete", ir.ClassPointer, ir.ClassString), false},
		{"clear", call("builtin.clear", ir.ClassPointer), false},
		{"no body, numbers", call("pkg.F", ir.ClassNumber, ir.ClassString), true},
		{"no body, pointer", call("pkg.F", ir.ClassPointer), false},
		{"unsupported", &sg.Instr{Op: ir.OpUnsupported}, false},
	}
	for _, c := range cases {
		if got := depWritesNothing(body(c.in), 0, map[*sg.Func]bool{}); got != c.want {
			t.Errorf("%s: depWritesNothing = %v, want %v", c.name, got, c.want)
		}
	}
}
