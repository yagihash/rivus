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

// The earlier closure that the new one calls is read from package state, or handed back by a getter.
var regs = map[string]Fn{}

var reg struct{ f Fn }

var kept Fn

func getKept() Fn { return kept }

func wrapRegs(s *St) Fn {
	p := regs["x"]
	return func(v string) {
		s.Last = v
		if p != nil {
			p(v)
		}
	}
}

func RegMapF() {
	a, b := &St{}, &St{}
	regs["x"] = wrapRegs(a)
	g := wrapRegs(b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

func wrapReg(s *St) Fn {
	p := reg.f
	return func(v string) {
		s.Last = v
		if p != nil {
			p(v)
		}
	}
}

func RegStructF() {
	a, b := &St{}, &St{}
	reg.f = wrapReg(a)
	g := wrapReg(b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

func wrapGot(s *St) Fn {
	p := getKept()
	return func(v string) {
		s.Last = v
		if p != nil {
			p(v)
		}
	}
}

func GetterF() {
	a, b := &St{}, &St{}
	kept = wrapGot(a)
	g := wrapGot(b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

func wrapKept(s *St) Fn { return wrap(getKept(), s) }

func GetterArgF() {
	a, b := &St{}, &St{}
	kept = wrapKept(a)
	g := wrapKept(b)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

// The getter is called through a function value and through an interface.
type getter interface{ get() Fn }

type keptGetter struct{}

func (keptGetter) get() Fn { return kept }

func wrapValue(s *St, get func() Fn) Fn { return wrap(get(), s) }

func GetterValueF() {
	a, b := &St{}, &St{}
	kept = wrapValue(a, getKept)
	g := wrapValue(b, getKept)
	g(lib.Source())
	lib.SinkAny(a.Last)
}

func wrapIface(s *St, h getter) Fn { return wrap(h.get(), s) }

func GetterIfaceF() {
	a, b := &St{}, &St{}
	kept = wrapIface(a, keptGetter{})
	g := wrapIface(b, keptGetter{})
	g(lib.Source())
	lib.SinkAny(a.Last)
}

// A call that is given and hands back nothing but a string brings nothing to the maker, whatever it reads.
var trace []string

func probe(at string) { trace = append(trace, at) }

func probedOf(s *St) Fn {
	probe("probedOf")
	return func(v string) { s.Last = v }
}

func ProbedC() {
	a, b := &St{}, &St{}
	f := probedOf(a)
	g := probedOf(b)
	f(lib.Source())
	g("")
	lib.SinkAny(b.Last)
}
