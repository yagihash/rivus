package taint

import (
	"iter"
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A function that is not read may write any part of what it can reach from its arguments, also what it reaches through
// the variadic arguments, a slice, a map or a struct, where the mark of the memory (noteOpaque) does not get. So
// emptyreceived.go asks by the data instead: whose value such a function was given, in any of those. It errs to the side
// of the finding: a function given only a part of a received value counts too. Kept only where some type has
// empty_when_received, or the rules have a pair of madeplace.go (whose question is the same: such a function may have
// written the field).

// hadKey is whose value a function that is not read had: a source (Real), or a parameter of this function.
type hadKey struct {
	origin strID
	param  int32
}

// noteHad remembers whose data the value gives a function that is not read, at the call by.
func (s *state) noteHad(v *sg.Value, by *sg.Instr) {
	if len(s.eng.receivedEmpty) == 0 && s.eng.made == nil {
		return
	}
	for e := range s.givenData(v) {
		s.addHad(e, by)
	}
}

// givenData is the data that a function that is not read gets with the value.
func (s *state) givenData(v *sg.Value) iter.Seq[Elem] {
	return func(yield func(Elem) bool) {
		if v == nil {
			return
		}
		switch v.Class {
		case ir.ClassPointer, ir.ClassContainer, ir.ClassInterface, ir.ClassStruct, ir.ClassFunc:
		default:
			return
		}
		// collect, not flatten: what a closure that is given captured counts as well
		for _, l := range append(slices.Clone(s.locs(v)), s.pointeeOfInterface(v)...) {
			for _, f := range s.collect(l) {
				if !yield(f.E) {
					return
				}
			}
		}
	}
}

// hadKeyOf is whose value the element is.
func hadKeyOf(e Elem) hadKey {
	if e.Kind == Param {
		return hadKey{param: e.Param}
	}
	return hadKey{origin: e.origin}
}

// addHad notes one element that such a function was given.
func (s *state) addHad(e Elem, by *sg.Instr) {
	k := hadKeyOf(e)
	old, ok := s.had[k]
	if ok && (old == by || old == multiMark) {
		return
	}
	if ok {
		s.had[k] = multiMark
	} else {
		if s.had == nil {
			s.had = map[hadKey]*sg.Instr{}
		}
		s.had[k] = by
	}
	s.hadVer++
	s.changed = true
}

// hadByOther reports whether a function that is not read, called other than by self, had data of the source of f.
func (s *state) hadByOther(f Elem, self *sg.Instr) bool {
	by, ok := s.had[hadKeyOf(f)]
	return ok && by != self
}

// hadData is the data of this function that stands for the index i of a callee's Summary.Had, where the summary is
// applied to argv. An index of a parameter is what was passed there. One below zero is an element that is no parameter
// (what recover() gives, recover.go; an element of an object that the callee returns, resultseed.go), translated as that
// element is everywhere else.
func (s *state) hadData(i int, argv []*sg.Value) []Elem {
	if i >= 0 {
		if i >= len(argv) {
			return nil
		}
		return slices.Collect(s.givenData(argv[i]))
	}
	var out []Elem
	for _, x := range s.expandParam(ParamElem(i, ""), argv, true) {
		out = append(out, x.E)
	}
	return out
}

// hadParams are the indexes of the parameters and of the other symbolic elements whose data a function that is not read
// had: the summary says them, and a caller notes each for its own data (hadData).
func (s *state) hadParams() []int {
	var out []int
	for k := range s.had {
		if k.origin == 0 {
			out = append(out, int(k.param))
		}
	}
	slices.Sort(out)
	return out
}
