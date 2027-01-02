// Package valuecalloperands: what a summary says of its parameters ("b holds o") is applied to the operands of a call of a function
// value in the order of the parameters: the value that is called is not one of them. Read one operand off, b would be x and o b.
package valuecalloperands

import "example.com/cases/lib"

type N struct {
	s string
	p *N
}

func link(x, b, o *N) { b.p = o }

func objects() (x, b, o *N) { return &N{p: &N{}}, &N{}, &N{} }

func Variable() {
	f := link
	x, b, o := objects()
	f(x, b, o)
	x.p.s = lib.Source() // @source(var_off)
	lib.Sink(b.s)        // @sink(none)
	b.p.s = lib.Source() // @source(var)
	lib.Sink(o.s)        // @sink(var)
}

// (the call and the accesses are in one function: a function that only hands its parameters on to a setter tells its callers
// nothing, direct call or not)
func apply(f func(x, b, o *N)) {
	x, b, o := objects()
	f(x, b, o)
	x.p.s = lib.Source() // @source(param_off)
	lib.Sink(b.s)        // @sink(none)
	b.p.s = lib.Source() // @source(param)
	lib.Sink(o.s)        // @sink(param)
}

func Parameter() { apply(link) }

type holder struct{ f func(x, b, o *N) }

func Field() {
	h := &holder{f: link}
	x, b, o := objects()
	h.f(x, b, o)
	x.p.s = lib.Source() // @source(field_off)
	lib.Sink(b.s)        // @sink(none)
	b.p.s = lib.Source() // @source(field)
	lib.Sink(o.s)        // @sink(field)
}

type linker struct{}

func (linker) link(x, b, o *N) { b.p = o }

// A method value is a function that calls the method, which is a setter calling a setter: only that nothing is read one
// operand off is checked.
func MethodValue() {
	f := linker{}.link
	x, b, o := objects()
	f(x, b, o)
	x.p.s = lib.Source() // @source(mval_off)
	lib.Sink(b.s)        // @sink(none)
}

func Literal() {
	x, b, o := objects()
	func(x, b, o *N) { b.p = o }(x, b, o)
	x.p.s = lib.Source() // @source(lit_off)
	lib.Sink(b.s)        // @sink(none)
	b.p.s = lib.Source() // @source(lit)
	lib.Sink(o.s)        // @sink(lit)
}

func Captured(seen *int) {
	f := func(x, b, o *N) { b.p = o; *seen++ }
	x, b, o := objects()
	f(x, b, o)
	x.p.s = lib.Source() // @source(cap_off)
	lib.Sink(b.s)        // @sink(none)
	b.p.s = lib.Source() // @source(cap)
	lib.Sink(o.s)        // @sink(cap)
}

// A summary that says "the slot of the first parameter holds the second": the found form of the other direction.
func pair(a, b *N) { a.p = b }

func Reversed() {
	f := pair
	_, a, b := objects()
	f(a, b)
	a.p.s = lib.Source() // @source(rev)
	lib.Sink(b.s)        // @sink(rev)
}
