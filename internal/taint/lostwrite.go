package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// In Dart, a closure that a constructor or init() keeps in a field writes an object that its maker had (`this`, a parameter).
// The function that calls it may have no step of the closure value that stands for that object (capAlias,
// capalias.go: in Dart a summary says one only for the closures that a result holds), so the write stays in the cells of
// the closure value and the object never sees it. Which object that is, is not known there, so it is said at the call
// that loses the write. In Go the objects of a captured function value are lost in the same way (callsCaptured).

// lostWrite is a call whose callee writes below a step of a captured value of a closure value.
type lostWrite struct {
	in   *sg.Instr
	step string
}

const (
	dartLostWriteDetail = "a closure kept in a value writes an object that it captured when it is called here (a value that a constructor, init() or another call filled, such as a field): the write is not followed to that object, so a later read of the object may not have what was written"
	goLostWriteDetail   = "a function value that this closure captured writes an object that it captured itself when it is called here: the write is not followed to that object, so a later read of the object may not have what was written (to say that what is read there is safe, check what the captured function writes)"
)

// calledByOthers is the functions that a call of another function of the project may reach. A function that is only
// named as a value (handed to a framework, registered) has no such call, and nor does one that only a dependency or
// itself calls: nothing applies its summary where a note would be made.
func calledByOthers(fns []*sg.Func) map[*sg.Func]bool {
	called := map[*sg.Func]bool{}
	for _, fn := range fns {
		if fn.Dep {
			continue // makes no note (pendLostWrite)
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall {
					continue
				}
				targets := in.CandidateFns
				if in.StaticID != "" {
					targets = []*sg.Func{in.Static}
				}
				for _, c := range targets {
					if c != nil && c != fn {
						called[c] = true
					}
				}
			}
		}
	}
	return called
}

// pendLostWrite keeps the write of the call at in to the destinations dsts that only a closure value holds. A
// destination below a parameter is not kept: the summary says the write to the callers, and the one that holds the
// object says it. In Dart, a function that no call reaches (calledByOthers) has no such caller, so the write below its
// parameters (`this` among them) is said here. A package variable's write reaches the callers as OutGlobal, which is not looked at, so it is said
// here.
func (s *state) pendLostWrite(in *sg.Instr, dsts []Loc) {
	if s.inDep() {
		return
	}
	uncalled := false
	switch ir.LangOf(ir.FuncID(s.fn.ID)) {
	case ir.LangDart:
		uncalled = !s.eng.called[s.fn]
	case ir.LangGo:
		if !callsCaptured(in) {
			return
		}
	default:
		return
	}
	for _, d := range dsts {
		step := lastCapStep(d.Path)
		if step == "" || d.Root.V == nil {
			continue
		}
		if _, param := s.paramRoot[d.Root]; param {
			if !uncalled {
				continue
			}
		} else if d.Root.V.Kind != sg.KResult && d.Root.V.Kind != sg.KGlobal {
			continue
		}
		// In Go, a closure that calls itself: what it captured is what this function has. In Dart the step names the
		// closure and not the instance, and a call of another instance, which captured another object, loses its write.
		if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangGo && strings.HasPrefix(step, s.capBaseOfOrigin(s.fn.ID)+":") {
			continue
		}
		w := lostWrite{in, step}
		if s.lostSeen[w] {
			continue
		}
		if s.lostSeen == nil {
			s.lostSeen = map[lostWrite]bool{}
		}
		s.lostSeen[w] = true
		s.lost = append(s.lost, w)
	}
}

// callsCaptured reports whether the function value that the call calls is, or is read out of, a captured variable.
// A closure that calls what it captured has no step that stands for the objects of that function value, so a write of it
// stays in the cells of the captured value.
func callsCaptured(in *sg.Instr) bool {
	if in.Callee == nil || in.Callee.Kind != ir.CalleeValue || len(in.Args) == 0 {
		return false
	}
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{in.Args[0]}
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		if v == nil || seen[v] {
			continue
		}
		seen[v] = true
		if v.Kind == sg.KFreeVar {
			return true
		}
		if v.Instr != nil {
			work = append(work, v.Instr.Args...)
		}
	}
	return false
}

// lostWrites says the writes that no variable of this function takes, once capAlias is final.
func (s *state) lostWrites() {
	said := map[*sg.Instr]bool{}
	for _, w := range s.lost {
		if len(s.capAlias[w.step]) > 0 || said[w.in] {
			continue
		}
		said[w.in] = true
		detail := dartLostWriteDetail
		if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangGo {
			detail = goLostWriteDetail
		}
		s.newNote(w.in, KindUnsupported, detail, "")
	}
}

// cutPathAt is p cut to the depth limit of this function. p is a place of a callee's summary, so its root is not known here.
func (s *state) cutPathAt(p string) string {
	c, _ := s.trunc(unknownRoot, p, s.k())
	return c
}

// lastCapStep is the last step of a captured value in the path p ("cap:<hash>:<i>"), or "".
func lastCapStep(p string) string {
	s := capScope(p)
	return s[strings.LastIndexByte(s, '/')+1:]
}

// capturedOnly says whether the element e of the output o is nothing that a call in the callee of the summary lost. The
// callee itself puts the closure into the place that o is below (the step capBase holds the closure), and either
//   - e is what the captured step of o itself (.../cap:X:i) holds: the captured value as it was when the closure was
//     made;
//   - the step holds a parameter, and the summary already writes e to the same place of that parameter (the write was
//     followed when the closure was made), or that place is the one that holds the closure (a copy of the object).
//     The path below the captured step is deeper than the same place of the parameter, so the depth limit (cut) can drop
//     a step of o that the other side keeps: the two are compared as cut below the captured step.
//
// What else a call in the callee wrote into a captured object stays a write: pendLostWrite leaves a write below a
// parameter to the caller.
func capturedOnly(sum *Summary, o Output, e Elem, cut func(string) string) bool {
	at := capScope(o.Path) // the place of the captured value that o is at or below
	if at == "" {
		return false
	}
	i := strings.LastIndexByte(at, '/')
	parent, step := at[:i], at[i+1:]
	holds := func(kind string, index int, at func(string) bool, is func(Elem) bool) bool {
		return slices.ContainsFunc(sum.Outputs, func(h Output) bool {
			return h.Kind == kind && h.Index == index && at(h.Path) &&
				slices.ContainsFunc(h.Elems, func(x OutElem) bool { return is(x.E) })
		})
	}
	isE := func(x Elem) bool { return x == e }
	is := func(path string) func(string) bool { return func(p string) bool { return p == path } }
	return holds(o.Kind, o.Index, is(parent+"/"+capBaseOfSeg(step)), isFuncElem) &&
		(holds(o.Kind, o.Index, is(at), isE) || holds(o.Kind, o.Index, is(at), func(x Elem) bool {
			if x.Kind != Param {
				return false
			}
			obj := x.Path() + o.Path[len(at):] // the place in the captured object that o is a copy of
			// whether the place p of the parameter is o, seen through the captured step
			followed := func(p string) bool {
				return p == obj || pathHasPrefix(p, x.Path()) && cut(at+p[len(x.Path()):]) == o.Path
			}
			return int(x.Param) == o.Index && obj == parent || holds(OutParam, int(x.Param), followed, isE)
		}))
}

// anyData says whether the elements hold a value, not only the functions that the object captured has.
func anyData(xs []expanded) bool {
	return slices.ContainsFunc(xs, func(x expanded) bool { return !isFuncElem(x.E) })
}
