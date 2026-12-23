package boundrecv

import "example.com/cases/lib"

// The two calls of takeOf share the step of the closure it returns, but each value that a call hands back writes to the argument of
// that call: the write through f1 is not read from b.
func SharedStepC() {
	a := &St{}
	b := &St{}
	f1 := takeOf(a)
	f2 := takeOf(b)
	_ = f2
	f1(lib.Source())
	lib.SinkAny(b.Last)
}

// A method value of a value receiver captures a copy of the variable: a write to it is not a write to the variable.
type Val struct{ Last string }

func (v Val) M(s string) { v.Last = s }

func ValueRecvC() {
	var v Val
	fire(Holder{H: v.M}, lib.Source())
	lib.SinkAny(v.Last)
}
