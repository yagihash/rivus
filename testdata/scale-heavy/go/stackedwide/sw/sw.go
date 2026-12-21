package sw

import (
	"scale/lib"
)

type W0 struct {
	F0 string
	F1 string
	F2 string
	F3 string
	F4 string
	F5 string
	F6 string
	F7 string
	N  *W1
}

type W1 struct {
	F0 string
	F1 string
	F2 string
	F3 string
	F4 string
	F5 string
	F6 string
	F7 string
	N  *W2
}

type W2 struct {
	F0 string
	F1 string
	F2 string
	F3 string
	F4 string
	F5 string
	F6 string
	F7 string
}

type Handler func(*W0) *W0

func Wrap0(next Handler) Handler {
	return func(r *W0) *W0 { return next(r) }
}

func Wrap1(next Handler) Handler {
	return func(r *W0) *W0 { return next(r) }
}

func Wrap2(next Handler) Handler {
	return func(r *W0) *W0 { return next(r) }
}

func Wrap3(next Handler) Handler {
	return func(r *W0) *W0 { return next(r) }
}

func Chain(h Handler) Handler {
	return Wrap0(Wrap1(Wrap2(Wrap3(h))))
}

// Pass gives the object back as it got it; every handler calls it.
func Pass(m *W0) *W0 { return m }

func H0(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F0) // @sink(sw_real)
	return v
}

func H1(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F1) // @sink(none)
	return v
}

func H2(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F0) // @sink(sw_real)
	return v
}

func H3(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F1) // @sink(none)
	return v
}

func H4(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F0) // @sink(sw_real)
	return v
}

func H5(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F1) // @sink(none)
	return v
}

func H6(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F0) // @sink(sw_real)
	return v
}

func H7(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F1) // @sink(none)
	return v
}

func H8(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F0) // @sink(sw_real)
	return v
}

func H9(r *W0) *W0 {
	v := Pass(r)
	lib.Sink(v.F1) // @sink(none)
	return v
}

// Run builds the request (the source is in two fields only) and gives it to every handler behind the wrappers.
func Run() {
	w0 := &W0{}
	w1 := &W1{}
	w0.N = w1
	w2 := &W2{}
	w1.N = w2
	w0.F0 = lib.Source() // @source(sw_real)
	w2.F0 = lib.Source()
	Chain(H0)(w0)
	Chain(H1)(w0)
	Chain(H2)(w0)
	Chain(H3)(w0)
	Chain(H4)(w0)
	Chain(H5)(w0)
	Chain(H6)(w0)
	Chain(H7)(w0)
	Chain(H8)(w0)
	Chain(H9)(w0)
}
