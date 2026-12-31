package structcopy

import "example.com/cases/lib"

// A summary that is full keeps the aliases it said before a copy into another argument was said: mk copies more fields between
// its arguments than a summary holds, and still says the copy inside the object that it hands back.

type many struct {
	f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, f10           held
	f11, f12, f13, f14, f15, f16, f17, f18, f19, f20, f21 held
	f22, f23, f24, f25, f26, f27, f28, f29, f30, f31, f32 held
}

type deep struct{ h *held }

func mk(a, r *many, q *held) *deep {
	a.f0, a.f1, a.f2, a.f3, a.f4, a.f5, a.f6, a.f7, a.f8, a.f9, a.f10 = r.f0, r.f1, r.f2, r.f3, r.f4, r.f5, r.f6, r.f7, r.f8, r.f9, r.f10
	a.f11, a.f12, a.f13, a.f14, a.f15, a.f16, a.f17, a.f18, a.f19, a.f20, a.f21 = r.f11, r.f12, r.f13, r.f14, r.f15, r.f16, r.f17, r.f18, r.f19, r.f20, r.f21
	a.f22, a.f23, a.f24, a.f25, a.f26, a.f27, a.f28, a.f29, a.f30, a.f31, a.f32 = r.f22, r.f23, r.f24, r.f25, r.f26, r.f27, r.f28, r.f29, r.f30, r.f31, r.f32
	c := *q
	return &deep{h: &c}
}

func CopyInAFullSummary() {
	q := &held{u: &cell{}}
	d := mk(&many{}, &many{}, q)
	d.h.u.v = lib.Source() // @source(full1)
	lib.Sink(q.u.v)        // @sink(full1)
}
