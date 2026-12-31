package sharedfields

import "example.com/cases/lib"

// The entries of a shared object take only the places of a full summary that the other aliases leave: the alias of a longer
// path to what the constructor was given stays when the fields of one object are more than a summary keeps.

type O struct{ val string }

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
	f32 *O
	f33 *O
	in  struct{ in struct{ u *O } }
}

func newWide(q *O) *Wide {
	w := &Wide{}
	o := &O{}
	w.f00 = o
	w.f01 = o
	w.f02 = o
	w.f03 = o
	w.f04 = o
	w.f05 = o
	w.f06 = o
	w.f07 = o
	w.f08 = o
	w.f09 = o
	w.f10 = o
	w.f11 = o
	w.f12 = o
	w.f13 = o
	w.f14 = o
	w.f15 = o
	w.f16 = o
	w.f17 = o
	w.f18 = o
	w.f19 = o
	w.f20 = o
	w.f21 = o
	w.f22 = o
	w.f23 = o
	w.f24 = o
	w.f25 = o
	w.f26 = o
	w.f27 = o
	w.f28 = o
	w.f29 = o
	w.f30 = o
	w.f31 = o
	w.f32 = o
	w.f33 = o
	w.in.in.u = q
	return w
}

func ManyFields() {
	q := &O{}
	w := newWide(q)
	w.in.in.u.val = lib.Source() // @source(manyfields)
	lib.Sink(q.val)              // @sink(manyfields)
}
