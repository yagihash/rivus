// Package keyedelemalias checks what gives up, or keeps, the cells of keyed elements: an element type under another name
// (elemname.go), a write of the key field through an address that was held (keyindex_heldaddr.go), and an append that puts
// elements after others (shiftIdx). Each case has a type of its own: what one does to the key is said of its type.
package keyedelemalias

import "example.com/cases/lib"

type a1 struct {
	k int
	v string
}
type a1Alias = a1

func first(q []a1Alias) string {
	if q[0].k == 1 {
		return q[0].v
	}
	return ""
}

// a read at a constant index under another name of the type
func ReadUnderAlias() {
	var q []a1
	q = append(q, a1{k: 1, v: lib.Source()}) // @source(alias)
	lib.Sink(first(q))                       // @sink(alias)
	for _, e := range q {
		if e.k == 2 {
			lib.Sink(e.v)
		}
	}
}

type a2 struct {
	k int
	v string
}
type a2Alias = a2

// a write of the key field under another name of the type
func WrittenUnderAlias(i int) {
	q := []a2{{k: 1, v: lib.Source()}} // @source(aliaswrite)
	var p []a2Alias = q
	p[i].k = 2
	for _, e := range q {
		if e.k == 2 {
			lib.Sink(e.v) // @sink(aliaswrite)
		}
	}
}

type a3 struct {
	k int
	v string
}
type a3Alias = a3

// the cells hold under both names where nothing gives them up
func KeptUnderAlias() {
	q := []a3{{k: 1, v: lib.Source()}, {k: 2, v: "x"}} // @source(kept)
	var p []a3Alias = q
	out := "none"
	for _, e := range p {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
	for _, e := range p {
		if e.k == 1 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(kept)
}

type h1 struct {
	k int
	v string
}
type hold1 struct{ p *h1 }

// a write through an address that a struct holds
func WrittenThroughHeld(i int) {
	q := []h1{{k: 1, v: lib.Source()}} // @source(held)
	h := hold1{&q[i]}
	h.p.k = 2
	for _, e := range q {
		if e.k == 2 {
			lib.Sink(e.v) // @sink(held)
		}
	}
}

type h2 struct {
	k int
	v string
}

func keep2(p *h2) struct{ p *h2 } { return struct{ p *h2 }{p} }

// the address is held by what a call was given it
func WrittenThroughCall(i int) {
	q := []h2{{k: 1, v: lib.Source()}} // @source(call)
	h := keep2(&q[i])
	h.p.k = 2
	for _, e := range q {
		if e.k == 2 {
			lib.Sink(e.v) // @sink(call)
		}
	}
}

type h3 struct {
	k string
	v string
}
type store3 struct{ s []h3 }
type hold3 struct{ p *h3 }

func (x *store3) at(k string) int {
	for i := 0; i < len(x.s); i++ {
		if x.s[i].k == k {
			return i
		}
	}
	x.s = append(x.s, h3{k: k})
	return len(x.s) - 1
}

// the elements that a search finds by a key, moved to another key through a held address
func SearchThroughHeld() {
	x := &store3{}
	i := x.at("a")
	x.s[i].v = lib.Source() // @source(search)
	h := hold3{&x.s[i]}
	h.p.k = "b"
	j := x.at("b")
	lib.Sink(x.s[j].v) // @sink(search)
}

type h4 struct {
	k int
	v string
}
type hold4 struct{ p *h4 }

// an address is held, and the key field is written only in a variable: the cells stay
func HeldNotWritten(i int) {
	q := []h4{{k: 1, v: lib.Source()}, {k: 2, v: "x"}} // @source(notwritten)
	h := hold4{&q[i]}
	h.p.v = "y"
	c := q[i]
	c.k = 2
	out := "none"
	for _, e := range q {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
	for _, e := range q {
		if e.k == 1 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(notwritten)
}

type h5 struct {
	k int
	v string
}

func (x *h5) renumber() { x.k = 3 }

// the key field is written through a pointer, and no address of an element is held: the cells stay
func WrittenNotHeld() {
	q := []h5{{k: 1, v: lib.Source()}, {k: 2, v: "x"}} // @source(notheld)
	(&h5{}).renumber()
	out := "none"
	for _, e := range q {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
	for _, e := range q {
		if e.k == 1 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(notheld)
}

type s1 struct {
	k int
	a [3]string
}

// the key field is written after the element is made (not in an element), so the cell of the key does not go with the element:
// an index below it is still its place in the element after an append that puts it after others
func AppendedIndexBelowKey() {
	var z s1
	lib.Sink(z.a[0])
	z.k = 5
	base := []s1{{k: 2}}
	more := []s1{{k: 1, a: [3]string{1: lib.Source()}}, {k: 3}} // @source(shift)
	q := append(base, more...)
	for _, e := range q {
		if e.k == 1 {
			x := e.a
			lib.Sink(x[1]) // @sink(shift)
		}
	}
	for _, e := range q {
		if e.k == 2 {
			x := e.a
			lib.Sink(x[1]) // @sink(none)
		}
	}
}

type p1 struct {
	k int
	v string
}
type p1Ptr = *p1

func first1(q []p1Ptr) string { return q[0].v }

// a read at a constant index of a slice of pointers gives nothing up for the slice of values
func PointersReadAtConstant() {
	lib.Sink(first1([]*p1{{k: 1}}))
	q := []p1{{k: 1, v: lib.Source()}, {k: 2, v: "x"}} // @source(pointers)
	out := "none"
	for _, e := range q {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
	// one constant only is compared with (as below)
	for _, e := range q {
		lib.Sink(e.v) // @sink(pointers)
	}
}

type p2 struct {
	k int
	v string
}
type hold5 struct{ p **p2 }

// the address of an element of a slice of pointers is no address of an element of the slice of values
func PointerElementHeld(i int) {
	ps := []*p2{{k: 1}}
	h := hold5{&ps[i]}
	(*h.p).k = 2
	q := []p2{{k: 1, v: lib.Source()}, {k: 2, v: "x"}} // @source(pointerheld)
	out := "none"
	for _, e := range q {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
	// one constant only is compared with, so that the tags of kinds (kindtag.go) do not tell the elements apart for this
	for _, e := range q {
		lib.Sink(e.v) // @sink(pointerheld)
	}
}
