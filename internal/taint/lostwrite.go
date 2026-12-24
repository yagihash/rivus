package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A closure that a constructor or init() keeps in a field writes an object that its maker had (`this`, a parameter).
// The function that calls it may have no step of the closure value that stands for that object (capAlias,
// capalias.go: in Dart a summary says one only for the closures that a result holds), so the write stays in the cells of
// the closure value and the object never sees it. Which object that is, is not known there, so it is said at the call
// that loses the write.

// lostWrite is a call whose callee writes below a step of a captured value of a closure value.
type lostWrite struct {
	in   *sg.Instr
	step string
}

// pendLostWrite keeps the write of the call at in to the destinations dsts that only a closure value holds. A
// destination below a parameter is not kept: the summary says the write to the callers, and the one that holds the
// object says it. A package variable's write reaches the callers as OutGlobal, which is not looked at, so it is said
// here.
func (s *state) pendLostWrite(in *sg.Instr, dsts []Loc) {
	if s.inDep() || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return
	}
	for _, d := range dsts {
		step := lastCapStep(d.Path)
		if step == "" || d.Root.V == nil || (d.Root.V.Kind != sg.KResult && d.Root.V.Kind != sg.KGlobal) {
			continue
		}
		if _, ok := s.paramRoot[d.Root]; ok {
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

// lostWrites says the writes that no variable of this function takes, once capAlias is final.
func (s *state) lostWrites() {
	said := map[*sg.Instr]bool{}
	for _, w := range s.lost {
		if len(s.capAlias[w.step]) > 0 || said[w.in] {
			continue
		}
		said[w.in] = true
		s.newNote(w.in, KindUnsupported, "a closure kept in a value writes an object that it captured when it is called here (a value that a constructor, init() or another call filled, such as a field): the write is not followed to that object, so a later read of the object may not have what was written", "")
	}
}

// lastCapStep is the last step of a captured value in the path p ("cap:<hash>:<i>"), or "".
func lastCapStep(p string) string {
	i := strings.LastIndex(p, "/cap:")
	if i < 0 {
		return ""
	}
	step := p[i+1:]
	if j := strings.IndexByte(step, '/'); j >= 0 {
		step = step[:j]
	}
	return step
}

// capturedOnly says whether the element e of the output o is only what a closure captured when the callee of the summary
// made it, not a write of a call: the callee itself puts the closure into the place that o is below (the step capBase
// holds the closure), and e is what the captured step of o itself (.../cap:X:i) holds. What a call in that callee wrote
// into a captured object is not held by the step itself, and stays a write: pendLostWrite leaves a write below a
// parameter to the caller.
func capturedOnly(sum *Summary, o Output, e Elem) bool {
	i := strings.LastIndex(o.Path, "/cap:")
	if i < 0 {
		return false
	}
	step := lastCapStep(o.Path)
	holds := func(path string, is func(Elem) bool) bool {
		return slices.ContainsFunc(sum.Outputs, func(h Output) bool {
			return h.Kind == o.Kind && h.Index == o.Index && h.Path == path &&
				slices.ContainsFunc(h.Elems, func(x OutElem) bool { return is(x.E) })
		})
	}
	return holds(o.Path[:i]+"/"+capBaseOfSeg(step), isFuncElem) &&
		holds(o.Path[:i]+"/"+step, func(x Elem) bool { return x == e })
}

// anyData says whether the elements hold a value, not only the functions that the object captured has.
func anyData(xs []expanded) bool {
	return slices.ContainsFunc(xs, func(x expanded) bool { return !isFuncElem(x.E) })
}
