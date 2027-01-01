package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// stopModule loads a module zz of one file.
func stopModule(t *testing.T, src string) *loaded {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": "package zz\n\n" + src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return loadIR(t, dir, "./...")
}

func funcNamed(t *testing.T, l *loaded, name string) *sg.Func {
	t.Helper()
	for _, f := range l.sg.Funcs {
		if len(f.Blocks) > 0 && strings.HasSuffix(f.ID, name) {
			return f
		}
	}
	t.Fatalf("no function %s", name)
	return nil
}

// The writes that a function makes to package variables are handed over after its summary: a limit that has passed stops
// them too.
func TestALimitStopsTheWritesToPackageVariables(t *testing.T) {
	var b strings.Builder
	b.WriteString("import \"os\"\n\nvar g struct {\n")
	for i := range manyFields {
		fmt.Fprintf(&b, "\tF%d string\n", i)
	}
	b.WriteString("}\n\nfunc set() {\n\tv := os.Getenv(\"X\")\n")
	for i := range manyFields {
		fmt.Fprintf(&b, "\tg.F%d = v\n", i)
	}
	b.WriteString("}\n")
	l := stopModule(t, b.String())
	rules := &model.Rules{
		CallSources: map[string][]model.Source{"os.Getenv": {{Kind: "call_result", Symbol: "os.Getenv", Labels: []string{"user_input"}}}},
		Sinks:       map[string][]model.Sink{},
	}
	written := func(stop bool) int {
		o := DefaultOptions()
		o.Workers = 1
		o.MemoryStop = &atomic.Bool{}
		hook := func(fn string) {
			if stop && strings.HasSuffix(fn, "set") {
				o.MemoryStop.Store(true)
			}
		}
		atSummary.Store(&hook)
		e := l.engine(l.sites(rules), rules, o)
		e.Run()
		n := 0
		for _, cells := range e.globals.cells {
			for _, set := range cells {
				n += len(set)
			}
		}
		return n
	}
	t.Cleanup(func() { atSummary.Store(nil) })

	if n := written(false); n < manyFields {
		t.Fatalf("the whole run has %d elements in package variables, want at least %d", n, manyFields)
	}
	if n := written(true); n > clockEvery {
		t.Errorf("the stopped function wrote %d elements to package variables", n)
	}
}

// A run that is told to stop for its memory is noticed by the work inside one instruction, long before the time limit.
func TestOutOfTimeSeesAMemoryStop(t *testing.T) {
	stop := &atomic.Bool{}
	stop.Store(true)
	s := &state{eng: &Engine{opts: Options{MemoryStop: stop}}, limit: time.Now().Add(time.Hour)}
	looks := 0
	for !s.outOfTime() {
		if looks++; looks > clockEvery {
			t.Fatalf("the stop was not seen within %d looks", clockEvery)
		}
	}
	if s.timeLimit != degMemoryStop {
		t.Errorf("stopped by %d, want the memory stop", s.timeLimit)
	}
}

// The stop for memory is looked at between the instructions too. The function is small, so that the look made inside the
// work of an instruction (once in clockEvery) does not come round.
func TestAnalyzeStopsOnAMemoryStop(t *testing.T) {
	l := stopModule(t, "type P struct{ A, B string }\n\nfunc pair(s string) P {\n\tvar p P\n\tp.A = s\n\tp.B = s\n\treturn p\n}\n")
	rules := testutil.Rules(t)
	o := DefaultOptions()
	o.MemoryStop = &atomic.Bool{}
	e := l.engine(l.sites(rules), rules, o)
	e.Run()
	s := e.newState(funcNamed(t, l, "pair"))
	// the flag is set at a look at the clock made after the parameters have their cells: the instructions are being applied
	clock := func() time.Time {
		if len(s.cells) > 0 {
			o.MemoryStop.Store(true)
		}
		return time.Now()
	}
	testClock.Store(&clock)
	t.Cleanup(func() { testClock.Store(nil) })
	s.analyze()
	if !o.MemoryStop.Load() {
		t.Fatal("the stop was never set")
	}
	if !s.exceeded || s.exceededBy != degMemoryStop {
		t.Errorf("exceeded = %v, by %d, want a stop for memory", s.exceeded, s.exceededBy)
	}
}

// The summary of a specialization that a limit stops is not whole: it is not kept, and the function has the note.
func TestAStoppedSummaryOfASpecializationIsNotKept(t *testing.T) {
	// m::get compares its parameter with "alpha" and branches, and m::main calls it with "beta": get is analysed again with the constant
	get := &ir.Func{
		ID: "m::get", Symbol: "m::get",
		Locals: make([]ir.Local, 3), Params: []ir.Param{{Name: "name"}},
		Blocks: []ir.Block{
			{ID: 0, Instrs: []ir.Instr{{Op: ir.OpParam, Index: 0, Dsts: []ir.LocalID{0}},
				{Op: ir.OpConst, Dsts: []ir.LocalID{1}, Const: &ir.Const{Kind: ir.ConstString, Value: "alpha"}},
				{Op: ir.OpCall, Dsts: []ir.LocalID{2}, Args: []ir.LocalID{0, 1}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: "std::cmp::PartialEq::eq"}}},
				Term: ir.Term{Kind: ir.TermBranch, Cond: 2}, Succs: []ir.Edge{{To: 1, Kind: ir.EdgeTrue}, {To: 2, Kind: ir.EdgeFalse}}},
			{ID: 1, Term: ir.Term{Kind: ir.TermReturn}},
			{ID: 2, Term: ir.Term{Kind: ir.TermReturn}},
		},
		Roots: []ir.BlockID{0},
	}
	caller := &ir.Func{
		ID: "m::main", Symbol: "m::main", Entry: true,
		Locals: make([]ir.Local, 1),
		Blocks: []ir.Block{{ID: 0, Instrs: []ir.Instr{
			{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstString, Value: "beta"}},
			{Op: ir.OpCall, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "m::get", Symbol: "m::get"}}},
			Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	prog := &ir.Program{Funcs: []*ir.Func{get, caller}}
	if err := prog.Validate(); err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	rules := &model.Rules{Sinks: map[string][]model.Sink{}}
	run := func(stop bool) *Engine {
		o := DefaultOptions()
		o.Workers = 1
		o.MemoryStop = &atomic.Bool{}
		summaries := 0
		hook := func(fn string) {
			// the first summary of get is its own, the second the one of the specialization that the call of main makes
			if fn == string(get.ID) {
				if summaries++; stop && summaries == 2 {
					o.MemoryStop.Store(true)
				}
			}
		}
		atSummary.Store(&hook)
		e := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, o)
		e.Run()
		return e
	}
	t.Cleanup(func() { atSummary.Store(nil) })

	if n := len(run(false).specs); n != 1 {
		t.Fatalf("the whole run keeps %d specializations, want 1", n)
	}
	e := run(true)
	if n := len(e.specs); n != 0 {
		t.Errorf("%d specializations are kept of a stopped summary", n)
	}
	noted := false
	for fn, by := range e.clockSkips {
		noted = noted || (fn.ID == string(get.ID) && by&degMemoryStop != 0)
	}
	if !noted {
		t.Errorf("get has no note of the memory stop: %v", e.clockSkips)
	}
}

// A limit that passes in a walk of the aliases, after the last unit of the summary stage asked, stops a specialization too:
// its summary is not kept, the function has the note, and the next user of the same key makes it again.
func TestAWalkStoppedInASpecializationIsNotKept(t *testing.T) {
	l := stopModule(t, `type T struct{ N int }

type P interface{ M() }

func (*T) M() {}

func box(t *T) P { return t }

func wrap(t *T, mode string) P {
	if mode == "x" {
		return box(t)
	}
	return nil
}

func one(b *T) P { return wrap(b, "x") }

func two(b *T) P { return wrap(b, "x") }
`)
	rules := &model.Rules{Sinks: map[string][]model.Sink{}}
	passed := false // whether the limit of the first specialization was made to pass
	run := func(stop bool) *Engine {
		o := DefaultOptions()
		o.Workers = 1
		over := false
		clock := func() time.Time {
			in := callersNamed()
			switch {
			case !stop || over:
			case !in["specOf"]:
				over = passed // the specialization is left: the time is the real one again
			case passed || in["summarize"] && in["pastLimit"]:
				passed = true
				return time.Now().Add(2 * time.Hour)
			}
			return time.Now()
		}
		testClock.Store(&clock)
		e := l.engine(l.sites(rules), rules, o)
		e.Run()
		return e
	}
	t.Cleanup(func() { testClock.Store(nil) })
	kept := func(e *Engine) (aliases []int) {
		for _, ent := range e.specs {
			aliases = append(aliases, len(ent.sum.Aliases))
		}
		return aliases
	}

	whole := kept(run(false))
	if len(whole) != 1 || whole[0] == 0 {
		t.Fatalf("the whole run keeps specializations with %v aliases, want one with some", whole)
	}
	e := run(true)
	if !passed {
		t.Fatal("no walk of the aliases asked in the summary stage of a specialization")
	}
	if got := kept(e); !slices.Equal(got, whole) {
		t.Errorf("specializations with %v aliases are kept, want %v: the second user makes it again", got, whole)
	}
	noted := false
	for fn, by := range e.clockSkips {
		noted = noted || (strings.HasSuffix(fn.ID, "wrap") && by&degFuncTimeout != 0)
	}
	if !noted {
		t.Errorf("wrap has no note of the limit: %v", e.clockSkips)
	}
}

// callersNamed are the names, without package and receiver, of the functions on the stack.
func callersNamed() map[string]bool {
	var pcs [64]uintptr
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs[:])])
	names := map[string]bool{}
	for {
		f, more := frames.Next()
		names[f.Function[strings.LastIndexByte(f.Function, '.')+1:]] = true
		if !more {
			return names
		}
	}
}
