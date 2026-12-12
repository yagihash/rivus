// Package boundrecv: a function value (a method value `x.M`, or a closure) that writes to the object it captured, and the write is
// read from the original variable. A function whose name ends in F must find the flow; one that ends in C has none.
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
