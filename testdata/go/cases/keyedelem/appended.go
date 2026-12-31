package keyedelem

import (
	"sort"
	"unsafe"

	"example.com/cases/lib"
)

// Elements appended together keep the cells of their keys where nothing can write the key field after the element is made
// (keyedelem_cell.go). Each case has a type of its own: what one does to the key is said of its type.

type a1 struct {
	k int
	v string
}

func AppendedTwo() {
	var q []a1
	var out string
	q = append(q, a1{k: 1, v: lib.Source()}, a1{k: 2, v: "x"}) // @source(two2)
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(none)
	out = "none"
	for _, f := range q {
		if f.k == 1 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(two2)
}

type a2 struct {
	k int
	v string
}

func moreA2(q []a2) []a2 {
	more := []a2{{k: 1, v: lib.Source()}, {k: 2, v: "x"}} // @source(more)
	return append(q, more...)
}

func AppendedMore() {
	var out string
	q := moreA2(nil)
	q = append(q, moreA2(nil)...)
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(none)
	out = "none"
	for _, f := range q {
		if f.k == 1 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(more)
}

type a3 struct {
	k int
	v string
}

func AppendedOneThenMore() {
	var q []a3
	var out string
	var p []a3
	p = append(p, a3{k: 1, v: lib.Source()}) // @source(otm)
	p = append(p, a3{k: 2, v: "x"})
	q = append(q, p...)
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(none)
	out = "none"
	for _, f := range q {
		if f.k == 1 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(otm)
}

type b1 struct {
	k int
	v string
}

func KeyWrittenOnCopy() {
	var q []b1
	var out string
	q = append(q, b1{k: 1, v: lib.Source()}, b1{k: 3, v: "x"}) // @source(copy)
	for _, f := range q {
		f.k = 2
		q = append(q, f)
	}
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(copy)
}

type b2 struct {
	k int
	v string
}

func KeyWrittenAtElem() {
	var q []b2
	var out string
	q = append(q, b2{k: 1, v: lib.Source()}, b2{k: 3, v: "x"}) // @source(elem)
	for i := range q {
		q[i].k = 2
	}
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(elem)
}

type b3 struct {
	k int
	v string
}

type holdB3 struct{ p *b3 }

func KeyWrittenThroughHolder() {
	var q []b3
	var out string
	q = append(q, b3{k: 1, v: lib.Source()}, b3{k: 3, v: "x"}) // @source(holder)
	for i := range q {
		h := holdB3{&q[i]}
		h.p.k = 2
	}
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(holder)
}

func setKind(p *int) { *p = 2 }

type b4 struct {
	k int
	v string
}

func KeyFieldAddressed() {
	var q []b4
	var out string
	q = append(q, b4{k: 1, v: lib.Source()}, b4{k: 3, v: "x"}) // @source(faddr)
	for i := range q {
		setKind(&q[i].k)
	}
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(faddr)
}

type b5 struct {
	k int
	v string
}

func KeyFieldPointer() {
	var q []b5
	var out string
	q = append(q, b5{k: 1, v: lib.Source()}, b5{k: 3, v: "x"}) // @source(fptr)
	for i := range q {
		p := &q[i].k
		*p = 2
	}
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(fptr)
}

type b6 struct {
	k int
	v string
}

func (f *b6) retag() { f.k = 2 }

func KeyWrittenByMethod() {
	var q []b6
	var out string
	q = append(q, b6{k: 1, v: lib.Source()}, b6{k: 3, v: "x"}) // @source(method)
	for i := range q {
		g := q[i].retag
		g()
	}
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(method)
}

type c1 struct {
	k int
	v string
}

func AppendedUnknownKey() {
	var q []c1
	var out string
	q = append(q, c1{k: len(out), v: lib.Source()}, c1{k: 3, v: "x"}) // @source(unkm)
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(unkm)
}

type c2 struct {
	k int
	v string
}

func AppendedOutside() {
	var q []c2
	var out string
	q = append(q, c2{k: 1, v: lib.Source()}, c2{k: 3, v: "x"}) // @source(outs)
	for _, f := range q {
		lib.Sink(f.v) // @sink(outs)
	}
	_ = out
	out = "none"
	for _, f := range q {
		if f.k == 1 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(outs)
}

type c3 struct {
	k int
	v string
}

func AppendedSorted() {
	var q []c3
	var out string
	q = append(q, c3{k: 1, v: lib.Source()}, c3{k: 2, v: "x"}) // @source(sorted)
	sort.Slice(q, func(i, j int) bool { return q[i].v < q[j].v })
	out = "none"
	for _, f := range q {
		if f.k == 1 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(sorted)
}

type c4 struct {
	k int
	v string
}

func AppendedViewed() {
	var q []c4
	var out string
	q = append(q, c4{k: 1, v: lib.Source()}, c4{k: 2, v: "x"}) // @source(view)
	q = append(q[1:], c4{k: 3, v: "y"})
	out = "none"
	for _, f := range q {
		if f.k == 1 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(view)
}

type c5 struct {
	k int
	v string
}

func AppendedPrefixed() {
	var q []c5
	var out string
	p := make([]c5, 2)
	q = append(p, c5{k: 1, v: lib.Source()}, c5{k: 2, v: "x"}) // @source(pre)
	out = "none"
	for _, f := range q {
		if f.k == 1 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(pre)
}

type c6 struct {
	k int
	v string
	p *string
}

func AppendedHeldPointer() {
	var q []c6
	var out string
	var x, y string
	q = append(q, c6{k: 1, p: &x}, c6{k: 2, p: &y})
	for _, f := range q {
		if f.k == 1 {
			*f.p = lib.Source() // @source(held)
		}
	}
	_ = out
	lib.Sink(x) // @sink(held)
}

type c7 struct {
	k int
	v string
	p *string
}

func AppendedHeldRead() {
	var q []c7
	var out string
	var x string
	x = lib.Source() // @source(hread)
	q = append(q, c7{k: 1, p: &x}, c7{k: 2, p: new(string)})
	for _, f := range q {
		if f.k == 1 {
			out = *f.p
		}
	}
	lib.Sink(out) // @sink(hread)
}

type c8 struct {
	k int
	v string
	m map[string]string
}

func AppendedHeldMap() {
	var q []c8
	var out string
	m := map[string]string{}
	q = append(q, c8{k: 1, m: m}, c8{k: 2, m: map[string]string{}})
	for _, f := range q {
		if f.k == 1 {
			f.m["a"] = lib.Source() // @source(hmap)
		}
	}
	_ = out
	lib.Sink(m["a"]) // @sink(hmap)
}

type d1 struct {
	k int
	v string
}

func KeyWrittenUnseen() {
	var q []d1
	var out string
	q = append(q, d1{k: 1, v: lib.Source()}, d1{k: 3, v: "x"}) // @source(unseen)
	for i := range q {
		*(*int)(unsafe.Pointer(&q[i])) = 2
	}
	out = "none"
	for _, f := range q {
		if f.k == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(unseen)
}

// What is below an element keeps its places when the elements are put after others.
type d2 struct {
	k int
	s string
	a [3]string
}

func AppendedAfterOthers() {
	var out string
	arr := [3]string{"x", lib.Source(), "y"} // @source(nest)
	more := []d2{{k: 1, a: arr}, {k: 2}}
	q := append([]d2{{k: 3}, {k: 4}}, more...)
	for _, f := range q {
		if f.k == 1 {
			a := f.a
			out = f.s
			out = a[1]
		}
	}
	lib.Sink(out) // @sink(nest)
}

// The key field of this type is exported in a program that code outside it may call: it may be written there, so the cells of
// the keys do not go with the elements.
type D3 struct {
	K int
	V string
}

func AppendedExported() {
	var q []D3
	out := "none"
	q = append(q, D3{K: 1, V: lib.Source()}, D3{K: 2, V: "x"}) // @source(exported)
	for _, f := range q {
		if f.K == 2 {
			out = f.V
		}
	}
	lib.Sink(out) // @sink(exported)
}

// Two names of one struct, told apart by a field each: a write of either field says nothing is fixed.
type d4 struct {
	k1, k2 int
	v      string
}

type d4a = d4

type holdD4 struct{ p *d4 }

func AppendedAliasOther() {
	var q []d4a
	for _, f := range q {
		if f.k2 == 1 {
			lib.Sink(f.v)
		}
	}
}

func AppendedAliasWritten() {
	var q []d4
	out := "none"
	q = append(q, d4{k1: 1, v: lib.Source()}, d4{k1: 3, v: "x"}) // @source(alias)
	for i := range q {
		h := holdD4{&q[i]}
		h.p.k1 = 2
	}
	for _, f := range q {
		if f.k1 == 2 {
			out = f.v
		}
	}
	lib.Sink(out) // @sink(alias)
}

// A read at a constant index does not see the cells of the keys, under any name of the struct: the elements are not told
// apart then, so the read under the other kind reports too.
type d5 struct {
	k int
	v string
}

type d5a = d5

func AppendedAliasIndexRead() {
	var q []d5
	q = append(q, d5{k: 1, v: lib.Source()}, d5{k: 2, v: "x"}) // @source(aidx)
	for _, f := range q {
		if f.k == 2 {
			lib.Sink(f.v) // @sink(aidx)
		}
	}
	var p []d5a = q
	lib.Sink(p[0].v) // @sink(aidx)
}

type d6 struct {
	k int
	v string
}

type d6a = d6

func AppendedAliasIndexAddr() {
	var q []d6
	q = append(q, d6{k: 1, v: lib.Source()}, d6{k: 2, v: "x"}) // @source(aaddr)
	for _, f := range q {
		if f.k == 2 {
			lib.Sink(f.v) // @sink(aaddr)
		}
	}
	var p []d6a = q
	e := &p[0]
	lib.Sink(e.v) // @sink(aaddr)
}

type d7 struct {
	k int
	v string
}

type d7a = d7

func firstD7(q []d7a) string {
	x := q[0]
	return x.v
}

func AppendedAliasIndexCallee() {
	var q []d7
	q = append(q, d7{k: 1, v: lib.Source()}, d7{k: 2, v: "x"}) // @source(acallee)
	for _, f := range q {
		if f.k == 2 {
			lib.Sink(f.v) // @sink(acallee)
		}
	}
	lib.Sink(firstD7(q)) // @sink(acallee)
}
