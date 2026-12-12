// Package boundrecv: a function value (a method value `x.M`, or a closure) that writes to the object it captured, and the write is
// read from the original variable. A function whose name ends in F must find the flow; one that ends in C has none; one that ends in FP has none either, but the approximation reports one (two calls of one function share the step of the closure: SharedStepFP), kept as expected: when it is fixed, rename it to end in C.
package boundrecv

import "example.com/cases/lib"

type St struct{ Last string }

func (s *St) Take(v string) { s.Last = v }

// Two fields: a write to one is not a write to the other.
type Two struct{ A, B string }

func (s *Two) TakeA(v string) { s.A = v }

type Fn func(string)

// --- called where it is made ---

func SameF() {
	st := &St{}
	f := st.Take
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func SameC() {
	st := &St{}
	other := &St{}
	f := other.Take
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func SameFieldC() {
	s := &Two{}
	f := s.TakeA
	f(lib.Source())
	lib.SinkAny(s.B)
}

// --- passed as an argument ---

func call(f func(string), v string) { f(v) }

func ArgF() {
	st := &St{}
	call(st.Take, lib.Source())
	lib.SinkAny(st.Last)
}

func ArgC() {
	st := &St{}
	other := &St{}
	call(other.Take, lib.Source())
	lib.SinkAny(st.Last)
}

// --- returned ---

func takeOf(s *St) Fn { return s.Take }

func closureOf(s *St) Fn { return func(v string) { s.Last = v } }

func again(s *St) Fn { return takeOf(s) }

func RetF() {
	st := &St{}
	f := takeOf(st)
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func RetC() {
	st := &St{}
	other := &St{}
	f := takeOf(other)
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func RetClosureF() {
	st := &St{}
	f := closureOf(st)
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func RetClosureC() {
	st := &St{}
	other := &St{}
	f := closureOf(other)
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func RetTwiceF() {
	st := &St{}
	f := again(st)
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func RetTwiceC() {
	st := &St{}
	other := &St{}
	f := again(other)
	f(lib.Source())
	lib.SinkAny(st.Last)
}

func takeAOf(s *Two) Fn { return s.TakeA }

func RetFieldC() {
	s := &Two{}
	f := takeAOf(s)
	f(lib.Source())
	lib.SinkAny(s.B)
}

func RetFieldF() {
	s := &Two{}
	f := takeAOf(s)
	f(lib.Source())
	lib.SinkAny(s.A)
}

// --- held in the field of a struct, or in an element of a slice, that is passed on ---

type Holder struct{ H Fn }

func fire(h Holder, v string) { h.H(v) }

func HolderF() {
	st := &St{}
	fire(Holder{H: st.Take}, lib.Source())
	lib.SinkAny(st.Last)
}

func HolderC() {
	st := &St{}
	other := &St{}
	fire(Holder{H: other.Take}, lib.Source())
	lib.SinkAny(st.Last)
}

func fireAll(hs []Fn, v string) {
	for _, h := range hs {
		h(v)
	}
}

func SliceF() {
	st := &St{}
	fireAll([]Fn{st.Take}, lib.Source())
	lib.SinkAny(st.Last)
}

func SliceC() {
	st := &St{}
	other := &St{}
	fireAll([]Fn{other.Take}, lib.Source())
	lib.SinkAny(st.Last)
}

type Route struct {
	Name string
	H    Fn
}

func run(t []Route, v string) {
	for _, r := range t {
		r.H(v)
	}
}

func TableF() {
	st := &St{}
	t := []Route{{Name: "a", H: st.Take}}
	run(t, lib.Source())
	lib.SinkAny(st.Last)
}

func TableC() {
	st := &St{}
	other := &St{}
	t := []Route{{Name: "a", H: other.Take}}
	run(t, lib.Source())
	lib.SinkAny(st.Last)
}
