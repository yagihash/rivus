package boundrecv

import "example.com/cases/lib"

// SharedStepFP: the two calls of takeOf share the step of the closure it returns, so a write through f1 is read from b as well.
// This is where the approximation ends; the flow is not there, and the finding is kept as expected.
func SharedStepFP() {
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
