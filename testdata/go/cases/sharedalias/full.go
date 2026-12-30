package sharedalias

import "example.com/cases/lib"

// The entries of a shared object take only the places of a full summary that the other aliases leave: a setter's alias of a
// longer path stays when a function has more of them than a summary keeps.

type Deep struct {
	o  *O
	in struct{ in struct{ u *O } }
}

// linkMany shares one object among nine parameters (36 pairs) and also stores q.
func linkMany(p0, p1, p2, p3, p4, p5, p6, p7, p8 *Deep, q *O) {
	o := &O{}
	p0.o = o
	p1.o = o
	p2.o = o
	p3.o = o
	p4.o = o
	p5.o = o
	p6.o = o
	p7.o = o
	p8.o = o
	p0.in.in.u = q
}

func ManyPairs() {
	q := &O{}
	p0, p1, p2, p3, p4, p5, p6, p7, p8 := &Deep{}, &Deep{}, &Deep{}, &Deep{}, &Deep{}, &Deep{}, &Deep{}, &Deep{}, &Deep{}
	linkMany(p0, p1, p2, p3, p4, p5, p6, p7, p8, q)
	p0.in.in.u.val = lib.Source() // @source(manypairs)
	lib.Sink(q.val)               // @sink(manypairs)
}

type Wide struct {
	f00 *O
	f01 *O
	f02 *O
	f03 *O
	f04 *O
	f05 *O
	f06 *O
	f07 *O
	f08 *O
	f09 *O
	f10 *O
	f11 *O
	f12 *O
	f13 *O
	f14 *O
	f15 *O
	f16 *O
	f17 *O
	f18 *O
	f19 *O
	f20 *O
	f21 *O
	f22 *O
	f23 *O
	f24 *O
	f25 *O
	f26 *O
	f27 *O
	f28 *O
	f29 *O
	f30 *O
	f31 *O
	in  struct{ in struct{ u *O } }
}

// fillWide puts one object into 32 fields, stores q and hands the object back.
func fillWide(b *Wide, q *O) *O {
	o := &O{}
	b.f00 = o
	b.f01 = o
	b.f02 = o
	b.f03 = o
	b.f04 = o
	b.f05 = o
	b.f06 = o
	b.f07 = o
	b.f08 = o
	b.f09 = o
	b.f10 = o
	b.f11 = o
	b.f12 = o
	b.f13 = o
	b.f14 = o
	b.f15 = o
	b.f16 = o
	b.f17 = o
	b.f18 = o
	b.f19 = o
	b.f20 = o
	b.f21 = o
	b.f22 = o
	b.f23 = o
	b.f24 = o
	b.f25 = o
	b.f26 = o
	b.f27 = o
	b.f28 = o
	b.f29 = o
	b.f30 = o
	b.f31 = o
	b.in.in.u = q
	return o
}

func ManyFields() {
	b, q := &Wide{}, &O{}
	fillWide(b, q)
	b.in.in.u.val = lib.Source() // @source(manyfields)
	lib.Sink(q.val)              // @sink(manyfields)
}
