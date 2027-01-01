package overwrite

import "example.com/cases/lib"

// What keeps a call from being taken for a write that takes away what a cell held. Each function ending in F has a flow that
// goes away when one of these is not asked.

func set(p *string) { *p = "k" }

type cellHolder struct{ p *string }

func setKeptIn(h *cellHolder, p *string) {
	*p = "k"
	h.p = p
}

// the callee stores the address
func CalleeStoresF() {
	x := "a"
	var h cellHolder
	setKeptIn(&h, &x)
	*h.p = lib.Source()
	lib.SinkAny(x)
}

func keepFirst(h *cellHolder, p, q *string) {
	h.p = p
	*q = "k"
}

// one address is given twice, and one of the two parameters keeps it
func GivenTwiceF() {
	x := "a"
	var h cellHolder
	keepFirst(&h, &x, &x)
	*h.p = lib.Source()
	lib.SinkAny(x)
}

func setFirstShowF(p, q *string) {
	*p = "k"
	lib.SinkAny(*q)
}

// the callee overwrites what another parameter points to, and reads this one
func OtherParamRead() {
	x := lib.Source()
	y := "a"
	setFirstShowF(&y, &x)
}

// the pointer is one of two variables
func OneOfTwoF(c bool) {
	x := lib.Source()
	y := "a"
	p := &x
	if c {
		p = &y
	}
	set(p)
	lib.SinkAny(x)
}

// another goroutine writes the variable
func WrittenByGoroutineF() {
	x := "a"
	go func() { x = lib.Source() }()
	set(&x)
	lib.SinkAny(x)
}

// the address is longer than the depth limit: its path is cut to the struct above, which the callee does not overwrite
func DeepCallF() {
	var d struct {
		a struct {
			b struct{ c struct{ g, h string } }
		}
	}
	d.a.b.c.g = lib.Source()
	set(&d.a.b.c.h)
	lib.SinkAny(d.a.b.c.g)
}

// the same for a store through the address
func DeepStoreF() {
	var d struct {
		a struct {
			b struct{ c struct{ g, h string } }
		}
	}
	d.a.b.c.g = lib.Source()
	p := &d.a.b.c.h
	*p = "k"
	lib.SinkAny(d.a.b.c.g)
}

func (o *obj) either(q *obj, c bool) *obj {
	o.a = "k"
	if c {
		return q
	}
	return o
}

// the result is one of two parameters
func EitherResultF(c bool) {
	var x, y obj
	p := x.either(&y, c)
	x.a = lib.Source()
	p.w("k")
	lib.SinkAny(x.a)
}

func (o *obj) orNil(c bool) *obj {
	o.a = "k"
	if c {
		return nil
	}
	return o
}

// the result may be nil
func NilResultF(c bool) {
	var x obj
	p := x.orNil(c)
	x.a = lib.Source()
	p.w("k")
	lib.SinkAny(x.a)
}

// a model says what the call gives back, not the body
func ModeledResultF() {
	var x obj
	p := x.modeled("k")
	x.a = lib.Source()
	p.w("k")
	lib.SinkAny(x.a)
}

func fillHeld(h *cellHolder) { *h.p = lib.Source() }

// A callee that lets the address out leaves it where a goroutine can write through it at any time: the write that comes
// after the goroutine is started takes nothing away.

func StoredThenWrittenF() {
	x := "a"
	var h cellHolder
	setKeptIn(&h, &x)
	go fillHeld(&h)
	set(&x)
	lib.SinkAny(x)
}

func GivenTwiceThenWrittenF() {
	x := "a"
	var h cellHolder
	keepFirst(&h, &x, &x)
	go fillHeld(&h)
	set(&x)
	lib.SinkAny(x)
}

func WrittenByStartedCalleeF() {
	x := "a"
	var h cellHolder
	h.p = &x
	go fillHeld(&h)
	set(&x)
	lib.SinkAny(x)
}

// the callee recovers: it may come back without having written
func setRecovered(p *string, f func()) {
	defer func() { _ = recover() }()
	f()
	*p = "k"
}

func RecoveredF(f func()) {
	x := lib.Source()
	setRecovered(&x, f)
	lib.SinkAny(x)
}

// the same for a function that returns its receiver: the result may be nil
func (o *obj) wRecovered(f func()) (r *obj) {
	defer func() { _ = recover() }()
	f()
	o.a = "k"
	return o
}

func RecoveredResultF(f func()) {
	var x obj
	p := x.wRecovered(f)
	x.a = lib.Source()
	p.w("k")
	lib.SinkAny(x.a)
}
