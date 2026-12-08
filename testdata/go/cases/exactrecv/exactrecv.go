package exactrecv

import "example.com/cases/lib"

// A call through an interface whose receiver was made in the same function from a value of one concrete type reaches
// that type's method, and nothing else can: the call carries no dynamic_dispatch. Where the shape of the function does
// not say so (the receiver is a parameter, φ joins two types, it went through a field, a closure or a pointer may change
// it), the note stays. Every interface has a second implementation, so that "there is one implementation" never decides.

// --- the note goes: a value of the type ---

type IL interface{ Run(s string) }

type implL struct{}

func (implL) Run(s string) {
	lib.Sink(s) // @sink(exact_lit)
}

type otherL struct{}

func (otherL) Run(s string) {}

func Lit() {
	var r IL = implL{}
	r.Run(lib.Source()) // @source(exact_lit)
	_ = IL(otherL{})
}

// --- the note goes: &T{} ---

type IR interface{ Run(s string) }

type implR struct{ n int }

func (*implR) Run(s string) {
	lib.Sink(s) // @sink(exact_ptr)
}

type otherR struct{}

func (otherR) Run(s string) {}

func Ptr() {
	var r IR = &implR{}
	r.Run(lib.Source()) // @source(exact_ptr)
	_ = IR(otherR{})
}

// --- the note goes: a value of a concrete type is converted, wherever it came from ---

type IV interface{ Run(s string) }

type implV struct{}

func (*implV) Run(s string) {
	lib.Sink(s) // @sink(exact_conv)
}

type otherV struct{}

func (otherV) Run(s string) {}

func conv(v *implV, s string) {
	var r IV = v
	r.Run(s)
}

func Conv() {
	conv(new(implV), lib.Source()) // @source(exact_conv)
	_ = IV(otherV{})
}

// --- the note goes: φ joins two values of the same type ---

type IS interface{ Run(s string) }

type implS struct{ n int }

func (implS) Run(s string) {
	lib.Sink(s) // @sink(exact_phi)
}

type otherS struct{}

func (otherS) Run(s string) {}

func PhiSame(c bool) {
	var r IS
	if c {
		r = implS{1}
	} else {
		r = implS{2}
	}
	r.Run(lib.Source()) // @source(exact_phi)
	_ = IS(otherS{})
}

// --- the note stays: the receiver is a parameter ---

type IP interface{ Run(s string) }

type implP struct{}

func (*implP) Run(s string) {
	lib.Sink(s) // @sink(kept_param)
}

type otherP struct{}

func (otherP) Run(s string) {}

func viaParam(r IP, s string) { r.Run(s) }

func Param() {
	viaParam(&implP{}, lib.Source()) // @source(kept_param)
	_ = IP(otherP{})
}

// --- the note stays: φ joins two types ---

type IF interface{ Run(s string) }

type implF struct{}

func (implF) Run(s string) {
	lib.Sink(s) // @sink(kept_phi)
}

type otherF struct{}

func (otherF) Run(s string) {}

func PhiTwo(c bool) {
	var r IF
	if c {
		r = implF{}
	} else {
		r = otherF{}
	}
	r.Run(lib.Source()) // @source(kept_phi)
}

// --- the note stays: the receiver went through a field ---

type IH interface{ Run(s string) }

type implH struct{}

func (implH) Run(s string) {
	lib.Sink(s) // @sink(kept_field)
}

type otherH struct{}

func (otherH) Run(s string) {}

type holder struct{ r IH }

func Field() {
	h := &holder{r: implH{}}
	h.r.Run(lib.Source()) // @source(kept_field)
	_ = IH(otherH{})
}

// --- the note stays: a closure may change the variable ---

type IC interface{ Run(s string) }

type implC struct{}

func (implC) Run(s string) {
	lib.Sink(s) // @sink(kept_closure)
}

type otherC struct{}

func (otherC) Run(s string) {}

func Closure(c bool) {
	var r IC = implC{}
	swap := func() { r = otherC{} }
	if c {
		swap()
	}
	r.Run(lib.Source()) // @source(kept_closure)
}

// --- the note stays: another function is given a pointer to the variable ---

type IQ interface{ Run(s string) }

type implQ struct{}

func (implQ) Run(s string) {
	lib.Sink(s) // @sink(kept_pointer)
}

type otherQ struct{}

func (otherQ) Run(s string) {}

func reset(r *IQ) { *r = otherQ{} }

func Pointer() {
	var r IQ = implQ{}
	reset(&r)
	r.Run(lib.Source()) // @source(kept_pointer)
}

// --- the note goes: an assertion to another interface keeps the type of the value ---

type IA interface{ Run(s string) }

type implA struct{}

func (implA) Run(s string) {
	lib.Sink(s) // @sink(exact_assert)
}

type otherA struct{}

func (otherA) Run(s string) {}

func Assert() {
	var i any = implA{}
	if r, ok := i.(IA); ok {
		r.Run(lib.Source()) // @source(exact_assert)
	}
	_ = IA(otherA{})
}

// --- the note stays: the asserted value came from a parameter ---

type IB interface{ Run(s string) }

type implB struct{}

func (implB) Run(s string) {
	lib.Sink(s) // @sink(kept_assert)
}

type otherB struct{}

func (otherB) Run(s string) {}

func assertParam(i any, s string) {
	if r, ok := i.(IB); ok {
		r.Run(s)
	}
}

func AssertParam() {
	assertParam(implB{}, lib.Source()) // @source(kept_assert)
	_ = IB(otherB{})
}
