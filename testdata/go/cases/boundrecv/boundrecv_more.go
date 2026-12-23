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

// A call hands back a closure that it was given, or one it made: the value may be the given one, which writes the object of the
// call that made it.
func pick(c bool, f Fn, s *St) Fn {
	if c {
		return f
	}
	return closureOf(s)
}

func PassThroughF() {
	a, b := &St{}, &St{}
	f := closureOf(a)
	g := pick(true, f, b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

// The closure that a call makes captures the one it was given, made by an earlier call of the same function.
func wrap(f Fn, s *St) Fn {
	return func(v string) {
		s.Last = v
		if f != nil {
			f(v)
		}
	}
}

func WrapTwiceF() {
	a, b := &St{}, &St{}
	f := wrap(nil, a)
	g := wrap(f, b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

// The closure that was given is in a field of an argument.
func pickHeld(c bool, h Holder, s *St) Fn {
	if c {
		return h.H
	}
	return closureOf(s)
}

func HeldF() {
	a, b := &St{}, &St{}
	g := pickHeld(true, Holder{H: closureOf(a)}, b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

// The closure that is handed back is kept in a package variable.
var stored Fn

func pickStored(c bool, s *St) Fn {
	if c {
		return stored
	}
	return closureOf(s)
}

func StoredF() {
	a, b := &St{}, &St{}
	stored = closureOf(a)
	g := pickStored(true, b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}
