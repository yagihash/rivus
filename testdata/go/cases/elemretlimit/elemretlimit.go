// Package elemretlimit: a function with more aliases than a summary says leaves out the element of a list before a field,
// though the path of the element is the shorter one.
package elemretlimit

import "example.com/cases/lib"

type leaf struct{ v string }

type fields struct {
	f00, f01, f02, f03, f04, f05, f06, f07, f08, f09, f10, f11, f12, f13, f14, f15, f16, f17, f18, f19, f20, f21, f22, f23, f24, f25, f26, f27, f28, f29, f30, f31 *leaf
}

type reg struct{ in *fields }

func pick(g *reg, q []*leaf, n int) *leaf {
	switch n {
	case 0:
		return g.in.f00
	case 1:
		return g.in.f01
	case 2:
		return g.in.f02
	case 3:
		return g.in.f03
	case 4:
		return g.in.f04
	case 5:
		return g.in.f05
	case 6:
		return g.in.f06
	case 7:
		return g.in.f07
	case 8:
		return g.in.f08
	case 9:
		return g.in.f09
	case 10:
		return g.in.f10
	case 11:
		return g.in.f11
	case 12:
		return g.in.f12
	case 13:
		return g.in.f13
	case 14:
		return g.in.f14
	case 15:
		return g.in.f15
	case 16:
		return g.in.f16
	case 17:
		return g.in.f17
	case 18:
		return g.in.f18
	case 19:
		return g.in.f19
	case 20:
		return g.in.f20
	case 21:
		return g.in.f21
	case 22:
		return g.in.f22
	case 23:
		return g.in.f23
	case 24:
		return g.in.f24
	case 25:
		return g.in.f25
	case 26:
		return g.in.f26
	case 27:
		return g.in.f27
	case 28:
		return g.in.f28
	case 29:
		return g.in.f29
	case 30:
		return g.in.f30
	case 31:
		return g.in.f31
	}
	return q[0]
}

func Fields(n int) {
	g, q := &reg{&fields{}}, []*leaf{{}}
	pick(g, q, n).v = lib.Source() // @source(limit)
	lib.Sink(g.in.f00.v)           // @sink(limit)
	lib.Sink(g.in.f01.v)           // @sink(limit)
	lib.Sink(g.in.f02.v)           // @sink(limit)
	lib.Sink(g.in.f03.v)           // @sink(limit)
	lib.Sink(g.in.f04.v)           // @sink(limit)
	lib.Sink(g.in.f05.v)           // @sink(limit)
	lib.Sink(g.in.f06.v)           // @sink(limit)
	lib.Sink(g.in.f07.v)           // @sink(limit)
	lib.Sink(g.in.f08.v)           // @sink(limit)
	lib.Sink(g.in.f09.v)           // @sink(limit)
	lib.Sink(g.in.f10.v)           // @sink(limit)
	lib.Sink(g.in.f11.v)           // @sink(limit)
	lib.Sink(g.in.f12.v)           // @sink(limit)
	lib.Sink(g.in.f13.v)           // @sink(limit)
	lib.Sink(g.in.f14.v)           // @sink(limit)
	lib.Sink(g.in.f15.v)           // @sink(limit)
	lib.Sink(g.in.f16.v)           // @sink(limit)
	lib.Sink(g.in.f17.v)           // @sink(limit)
	lib.Sink(g.in.f18.v)           // @sink(limit)
	lib.Sink(g.in.f19.v)           // @sink(limit)
	lib.Sink(g.in.f20.v)           // @sink(limit)
	lib.Sink(g.in.f21.v)           // @sink(limit)
	lib.Sink(g.in.f22.v)           // @sink(limit)
	lib.Sink(g.in.f23.v)           // @sink(limit)
	lib.Sink(g.in.f24.v)           // @sink(limit)
	lib.Sink(g.in.f25.v)           // @sink(limit)
	lib.Sink(g.in.f26.v)           // @sink(limit)
	lib.Sink(g.in.f27.v)           // @sink(limit)
	lib.Sink(g.in.f28.v)           // @sink(limit)
	lib.Sink(g.in.f29.v)           // @sink(limit)
	lib.Sink(g.in.f30.v)           // @sink(limit)
	lib.Sink(g.in.f31.v)           // @sink(limit)
	lib.Sink(q[0].v)               // @sink(none)
}

type box struct{ v string }

func (b *box) set(v string) { b.v = v }

type setter interface{ set(string) }

// Full too, with an element that is a pointer and one that is an interface value: the latter is left out first.
func both(g *reg, q []*leaf, r []setter, n int) (*leaf, setter) {
	switch n {
	case 0:
		return g.in.f00, nil
	case 1:
		return g.in.f01, nil
	case 2:
		return g.in.f02, nil
	case 3:
		return g.in.f03, nil
	case 4:
		return g.in.f04, nil
	case 5:
		return g.in.f05, nil
	case 6:
		return g.in.f06, nil
	case 7:
		return g.in.f07, nil
	case 8:
		return g.in.f08, nil
	case 9:
		return g.in.f09, nil
	case 10:
		return g.in.f10, nil
	case 11:
		return g.in.f11, nil
	case 12:
		return g.in.f12, nil
	case 13:
		return g.in.f13, nil
	case 14:
		return g.in.f14, nil
	case 15:
		return g.in.f15, nil
	case 16:
		return g.in.f16, nil
	case 17:
		return g.in.f17, nil
	case 18:
		return g.in.f18, nil
	case 19:
		return g.in.f19, nil
	case 20:
		return g.in.f20, nil
	case 21:
		return g.in.f21, nil
	case 22:
		return g.in.f22, nil
	case 23:
		return g.in.f23, nil
	case 24:
		return g.in.f24, nil
	case 25:
		return g.in.f25, nil
	case 26:
		return g.in.f26, nil
	case 27:
		return g.in.f27, nil
	case 28:
		return g.in.f28, nil
	case 29:
		return g.in.f29, nil
	case 30:
		return g.in.f30, nil
	}
	return q[0], r[0]
}

func Both(n int) {
	g, q, b := &reg{&fields{}}, []*leaf{{}}, &box{}
	p, i := both(g, q, []setter{b}, n)
	p.v = lib.Source()  // @source(ptrelem)
	lib.Sink(q[0].v)    // @sink(ptrelem)
	i.set(lib.Source()) // @source(ifaceelem)
	lib.Sink(b.v)       // @sink(none)
}
