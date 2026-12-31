// Package chanret: a pointer or an interface value that a callee receives from a channel of its parameter or receiver
// and returns is what was sent on the channel in the caller. Which value of the channel it is is not told.
package chanret

import "example.com/cases/lib"

type leaf struct{ v, w string }

type box struct{ c chan *leaf }

func get(c chan *leaf) *leaf { return <-c }

func getOK(c chan *leaf) *leaf {
	l, ok := <-c
	if !ok {
		return nil
	}
	return l
}

func getSelect(c chan *leaf, done chan struct{}) *leaf {
	select {
	case l := <-c:
		return l
	case <-done:
		return nil
	}
}

func getRange(c <-chan *leaf) *leaf {
	for l := range c {
		return l
	}
	return nil
}

func (b *box) get() *leaf { return <-b.c }

func outer(c chan *leaf) *leaf { return get(c) }

func Inside() {
	o, other := &leaf{}, &leaf{}
	c := make(chan *leaf, 1)
	c <- o
	(<-c).v = lib.Source() // @source(inside)
	lib.Sink(o.v)          // @sink(inside)
	lib.Sink(o.w)          // @sink(none)
	lib.Sink(other.v)      // @sink(none)
}

func Across() {
	o, other := &leaf{}, &leaf{}
	c := make(chan *leaf, 1)
	c <- o
	get(c).v = lib.Source() // @source(across)
	lib.Sink(o.v)           // @sink(across)
	lib.Sink(o.w)           // @sink(none)
	lib.Sink(other.v)       // @sink(none)
}

func CommaOK() {
	o, other := &leaf{}, &leaf{}
	c := make(chan *leaf, 1)
	c <- o
	getOK(c).v = lib.Source() // @source(commaok)
	lib.Sink(o.v)             // @sink(commaok)
	lib.Sink(other.v)         // @sink(none)
}

func Select() {
	o, other := &leaf{}, &leaf{}
	c := make(chan *leaf, 1)
	c <- o
	getSelect(c, nil).v = lib.Source() // @source(sel)
	lib.Sink(o.v)                      // @sink(sel)
	lib.Sink(other.v)                  // @sink(none)
}

func Range() {
	o, other := &leaf{}, &leaf{}
	c := make(chan *leaf, 1)
	c <- o
	getRange(c).v = lib.Source() // @source(rng)
	lib.Sink(o.v)                // @sink(rng)
	lib.Sink(other.v)            // @sink(none)
}

func Method() {
	o, other := &leaf{}, &leaf{}
	b := &box{c: make(chan *leaf, 1)}
	b.c <- o
	b.get().v = lib.Source() // @source(method)
	lib.Sink(o.v)            // @sink(method)
	lib.Sink(other.v)        // @sink(none)
}

func TwoLevels() {
	o, other := &leaf{}, &leaf{}
	c := make(chan *leaf, 1)
	c <- o
	outer(c).v = lib.Source() // @source(levels)
	lib.Sink(o.v)             // @sink(levels)
	lib.Sink(other.v)         // @sink(none)
}

// The read direction: what was written to the object is read through the result.
func Read() {
	o := &leaf{v: lib.Source()} // @source(read)
	c := make(chan *leaf, 1)
	c <- o
	lib.Sink(get(c).v) // @sink(read)
	lib.Sink(get(c).w) // @sink(none)
}

// The object is sent by a callee.
func put(c chan *leaf, l *leaf) { c <- l }

func PutThenGet() {
	o, other := &leaf{}, &leaf{}
	c := make(chan *leaf, 1)
	put(c, o)
	get(c).v = lib.Source() // @source(putget)
	lib.Sink(o.v)           // @sink(putget)
	lib.Sink(other.v)       // @sink(none)
}

type setter interface{ set(string) }

func (l *leaf) set(s string) { l.v = s }

func getI(c chan setter) setter { return <-c }

func outerI(c chan setter) setter { return getI(c) }

func Iface() {
	o, other := &leaf{}, &leaf{}
	c := make(chan setter, 1)
	c <- o
	getI(c).set(lib.Source()) // @source(iface)
	lib.Sink(o.v)             // @sink(iface)
	lib.Sink(o.w)             // @sink(none)
	lib.Sink(other.v)         // @sink(none)
}

func IfaceTwoLevels() {
	o, other := &leaf{}, &leaf{}
	c := make(chan setter, 1)
	c <- o
	outerI(c).set(lib.Source()) // @source(ifacelevels)
	lib.Sink(o.v)               // @sink(ifacelevels)
	lib.Sink(other.v)           // @sink(none)
}

// A value that is received is a copy: what is written to it is not seen in the object that was sent.
type vals struct{ v string }

func getV(c chan vals) vals { return <-c }

func Value() {
	o := vals{}
	c := make(chan vals, 1)
	c <- o
	x := getV(c)
	x.v = lib.Source() // @source(value)
	lib.Sink(o.v)      // @sink(none)
}

// Which of the values sent was received is not told: a write through the result is one to each of them.
func TwoSent() {
	o, o2, other := &leaf{}, &leaf{}, &leaf{}
	c := make(chan *leaf, 2)
	c <- o
	c <- o2
	get(c).v = lib.Source() // @source(twosent)
	lib.Sink(o.v)           // @sink(twosent)
	lib.Sink(o2.v)          // @sink(twosent)
	lib.Sink(other.v)       // @sink(none)
}
