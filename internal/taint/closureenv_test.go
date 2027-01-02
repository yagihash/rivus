package taint

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// sg.Program.HasEnv is a mark of the whole program, which a Rust closure read beside the Go code sets: the Go functions have
// the same findings and notes with it. The Go cases are the programs, all read at once.
func TestHasEnvDoesNotChangeGo(t *testing.T) {
	said := func(hasEnv bool) []string {
		prog := loadIR(t, testutil.Testdata(), "./cases/...")
		prog.sg.HasEnv = hasEnv
		rules := testutil.Rules(t)
		rules.Expand(prog.gossa, 0)
		res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
		var out []string
		add := func(v any) {
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, string(b))
		}
		for _, f := range res.Findings {
			add(f)
		}
		for _, u := range res.Uncertainties {
			add(u)
		}
		slices.Sort(out)
		return out
	}
	off, on := said(false), said(true)
	if len(off) == 0 {
		t.Fatal("nothing found in the cases")
	}
	for _, l := range off {
		if _, ok := slices.BinarySearch(on, l); !ok {
			t.Errorf("lost with HasEnv: %.300s", l)
		}
	}
	for _, l := range on {
		if _, ok := slices.BinarySearch(off, l); !ok {
			t.Errorf("added with HasEnv: %.300s", l)
		}
	}
}

// The decisions that no Go program above tells apart, asked in a program with HasEnv: a function that is not Rust's is
// decided as without it.
func TestClosureEnvsAreRustsAlone(t *testing.T) {
	e := &Engine{prog: &sg.Program{HasEnv: true, ByID: map[string]*sg.Func{}}}
	call := &sg.Instr{Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "bodiless"}}
	pointer := &sg.Value{Type: "*example.com/p.T", Class: ir.ClassPointer}
	for _, c := range []struct {
		id   string
		rust bool
	}{{"example.com/p.f", false}, {"package:p/p.dart#f", false}, {"p::f", true}} {
		s := e.newState(&sg.Func{ID: c.id, IR: &ir.Func{}})
		if got := pointsToContainerVar(s, pointer); got != c.rust {
			t.Errorf("%s: any pointer is a container's variable = %v, want %v", c.id, got, c.rust)
		}
		if got := s.bodilessStaticCall(call); got != c.rust {
			t.Errorf("%s: a call without a body keeps the cell ordered = %v, want %v", c.id, got, c.rust)
		}
		if got := s.optionPayloadFree("/Some.0/1"); got != c.rust {
			t.Errorf("%s: the Some.0 step is free = %v, want %v", c.id, got, c.rust)
		}
	}
	// a Dart dependency in a recursion is cut with a Rust crate beside it too
	fn := &sg.Func{ID: "package:d/d.dart#f", Dep: true, IR: &ir.Func{}}
	e.namedCyclesOnce.Do(func() { e.namedCycles = map[*sg.Func]int{fn: 1} })
	if !e.newState(fn).cutsCaptures() {
		t.Error("the captures of a recursive Dart dependency are not cut")
	}
}
