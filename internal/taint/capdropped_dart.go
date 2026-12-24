package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// What the closures that a Dart dependency makes drop, read from the form of the program as droppedCaps reads the Go
// one. A closure drops a value it captured when it does not carry it (capCarried) and is used otherwise than by calling
// it where it is, another closure capturing it included, or when it carries it and the function of a dependency that it
// is given to keeps it (a constructor that puts a callback in a field, whose method calls it later). A closure that
// captures another closure drops what that one captured, and what a call of it is given: the inner one may write it to a
// variable that nothing then reads.

const dartDroppedDetail = "capture_unbound: what is passed to this function of a dependency is captured by, or given to, closures that do not carry it (one that is stored, returned, kept by the function it is given to, or captured by another closure): the flows that go through it are not followed (to say that the value does not come out of it, check what those closures read and write)"

// dropsCaps reports whether id is in a language whose dependencies are read for what their closures drop. The standard
// library of Go is not one: its rows say what it does with a function.
func dropsCaps(id string) bool {
	switch ir.LangOf(ir.FuncID(id)) {
	case ir.LangGo:
		return !isGoStdFunc(id)
	case ir.LangDart:
		return true
	}
	return false
}

// dartDropped is the parameters of s.fn whose values the closure that in makes drops.
func (s *state) dartDropped(o *paramOrigins, in *sg.Instr, keeps map[*sg.Func]uint64) uint64 {
	var mask uint64
	if fn := s.closureMade(in); fn != nil && escapes(o.use, in.Dsts[0]) {
		kept := s.eng.keptByCallee(o.use, in.Dsts[0], keeps)
		for i, a := range in.Args {
			if kept || !s.capCarried(in, fn, i) {
				mask |= o.of(a)
			}
		}
	}
	for _, a := range in.Args {
		inner := makerOf(o.use, a)
		if inner == nil || len(inner.Args) == 0 {
			continue
		}
		for _, c := range inner.Args {
			mask |= o.of(c)
		}
		for _, x := range copiesOf(o.use, in.Dsts[0]) {
			for _, u := range o.use[x] {
				if u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeValue && u.Args[0] == x {
					for _, arg := range u.Args[1:] {
						mask |= o.of(arg)
					}
				}
			}
		}
	}
	return mask
}

// closureMade is the function of the closure that in makes, when what it captured is known.
func (s *state) closureMade(in *sg.Instr) *sg.Func {
	if in.IR == nil {
		return nil
	}
	fn := s.eng.prog.ByID[string(in.IR.Func)]
	if fn == nil || len(fn.FreeVars) != len(in.Args) {
		return nil
	}
	return fn
}

// copiesOf is v and the values that are copies or φ of it.
func copiesOf(use map[*sg.Value][]*sg.Instr, v *sg.Value) []*sg.Value {
	out := []*sg.Value{v}
	for i := 0; i < len(out); i++ {
		for _, u := range use[out[i]] {
			if u.Op != sg.OpPhi && u.Op != ir.OpCopy {
				continue
			}
			for _, d := range u.Dsts {
				if !slices.Contains(out, d) {
					out = append(out, d)
				}
			}
		}
	}
	return out
}

// makerOf is the instruction that made the closure that v is a copy of, or that the variable v holds.
func makerOf(use map[*sg.Value][]*sg.Instr, v *sg.Value) *sg.Instr {
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if x == nil || seen[x] || x.Instr == nil {
			continue
		}
		seen[x] = true
		switch in := x.Instr; in.Op {
		case ir.OpMakeClosure:
			return in
		case sg.OpPhi, ir.OpCopy:
			work = append(work, in.Args...)
		case ir.OpAlloc:
			for _, u := range use[x] {
				if u.Op == ir.OpStore && len(u.Args) == 2 && u.Args[0] == x {
					work = append(work, u.Args[1])
				}
			}
		}
	}
	return nil
}

// keptByCallee reports whether a function of a dependency that the closure v is given to uses the parameter otherwise
// than by calling it. keeps holds, for each function asked about, the parameters that it does so (the first 64).
func (e *Engine) keptByCallee(use map[*sg.Value][]*sg.Instr, v *sg.Value, keeps map[*sg.Func]uint64) bool {
	for _, x := range copiesOf(use, v) {
		for _, u := range use[x] {
			ids, args := depCallees(u)
			i := slices.Index(args, x)
			if i < 0 || i >= 64 {
				continue
			}
			for _, id := range ids {
				g := e.prog.ByID[id]
				if g == nil {
					continue
				}
				m, ok := keeps[g]
				if !ok {
					m = keptParams(g)
					keeps[g] = m
				}
				if m&(1<<i) != 0 {
					return true
				}
			}
		}
	}
	return false
}

func keptParams(g *sg.Func) uint64 {
	var out uint64
	use := useIndexOf(g)
	for v := range use {
		if v.Kind == sg.KParam && v.Func == g && v.Param < 64 && escapes(use, v) {
			out |= 1 << v.Param
		}
	}
	return out
}
