package taint

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A guard of a field or of a bound value (dispatchSpec.spare) is decided where a caller applies the summary of the
// function it is on (callInfo.feasible). A flow whose source and sink are both below that function is a finding made
// in it, which no caller judges: heldNever asks every call of the function instead, with the same feasible.
//
// "Every call" is every call the program has, which is every call there is only when nothing else can make one:
//   - a function with a receiver may be called through an interface or a dynamic value, by a call that lists no
//     candidate;
//   - a function used as a value, a closure, an entry, and what a framework or the SDK calls are called by code that
//     passes what it likes (fieldConsts.external);
//   - an exported function of a package with no main may be called by the user of the library;
//   - a dependency's body is read only in part;
//   - what is not read may hold a call: a package with an instruction that is not read (and, for an exported function,
//     any such package), and any function or file of the program that is left out.
//
// A call that is deferred or started as a goroutine is not decided either. As for the constants of the fields
// (fieldconsts.go), what calls by a symbol from outside the language (//go:linkname, cgo) is not seen.

// heldUnits are the units that code is visible in: a Go package (the directory of its files) and a Dart library.
type heldUnits struct {
	// starts are the units that have a main, and unread those with an instruction that is not read.
	starts, unread map[string]bool
	// missing says that code of the program is not in the analysis (a function or a package that was left out, a file
	// read from a broken tree). Its calls are nowhere, and what it calls is not told.
	missing bool
}

func unitOf(f *sg.Func) string {
	if ir.LangOf(ir.FuncID(f.ID)) == ir.LangDart {
		lib, _, _ := strings.Cut(f.ID, "#")
		return lib
	}
	return filepath.Dir(f.Pos.File)
}

func newHeldUnits(p *sg.Program) *heldUnits {
	u := &heldUnits{starts: map[string]bool{}, unread: map[string]bool{}}
	for _, e := range p.IR.LoadErrors {
		u.missing = u.missing || e.Unread
	}
	for _, f := range p.IR.FnSkipped {
		u.missing = u.missing || !f.Dependency
	}
	for _, f := range p.Funcs {
		if f.Entry && startsProgram(f) {
			u.starts[unitOf(f)] = true
		}
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpUnsupported {
					u.unread[unitOf(f)] = true
				}
			}
		}
	}
	return u
}

// seenCalls are the calls of fn, when they are all the calls there can be and each is one that is made where it is
// written.
func (u *heldUnits) seenCalls(c *fieldConsts, fn *sg.Func) ([]*sg.Instr, bool) {
	if u.missing || !decidesByFields(fn) || fn.Recv || fn.Dep || c.external[fn] {
		return nil, false
	}
	unit := unitOf(fn)
	if u.unread[unit] || fn.Exported && (!u.starts[unit] || len(u.unread) > 0) {
		return nil, false
	}
	for _, in := range c.callers[fn] {
		if in.IR.Go || in.IR.Defer {
			return nil, false
		}
	}
	return c.callers[fn], true
}

type heldNeverQuestion struct {
	fn    *sg.Func
	guard string
}

// heldNeverAnswers is what heldNever knows of the program, and its answers: one question is asked for every flow under
// the guard.
type heldNeverAnswers struct {
	once  sync.Once
	units *heldUnits
	memo  sync.Map // heldNeverQuestion -> bool
}

// heldNever says that a flow found under the guards cannot happen: one of them is a guard of a field or of a bound value,
// and no call of its function passes an object that it allows.
func (s *state) heldNever(guards []Guard) bool {
	for _, g := range guards {
		if g.disp == nil || !g.disp.spare() {
			continue
		}
		a := &s.eng.heldNevers
		q := heldNeverQuestion{g.fn, g.key()}
		never, ok := a.memo.Load(q)
		if !ok {
			a.once.Do(func() { a.units = newHeldUnits(s.eng.prog) })
			excluded := false
			never = s.noCallAllows(g, map[heldNeverQuestion]bool{}, &excluded) && excluded
			a.memo.Store(q, never)
		}
		if never.(bool) {
			return true
		}
	}
	return false
}

// noCallAllows says that no call of the function of the guard g allows it: each passes an object that cannot take the
// way, or passes a parameter of its own function on, whose calls are asked in turn. asked holds the questions under
// way: a recursion that passes the same parameter on brings no other object. excluded is set when an object was left
// out, without which the function is called by its own recursion only, or not at all.
func (s *state) noCallAllows(g Guard, asked map[heldNeverQuestion]bool, excluded *bool) bool {
	fn := g.fn
	q := heldNeverQuestion{fn, g.key()}
	if asked[q] {
		return true
	}
	asked[q] = true
	consts := s.eng.fieldConsts()
	calls, ok := s.eng.heldNevers.units.seenCalls(consts, fn)
	if !ok {
		return false
	}
	for _, in := range calls {
		ci := &callInfo{fn: in.Block.Func, instr: in, pos: in.Pos, argv: in.Args, written: true, consts: consts, built: s.eng.builtTypes(), fields: s.eng.fieldAnswers()}
		if !ci.feasible([]Guard{g}) {
			*excluded = true
			continue
		}
		up, ok := s.liftDispatch(ci, g)
		if !ok || !s.noCallAllows(up, asked, excluded) {
			return false
		}
	}
	return true
}
