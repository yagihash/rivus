package wc

import (
	"scale/lib"
)

type Req struct{ Q string }

type Handler func(*Req) string

// Wrap0 calls the next step, which it is given as a function value.
func Wrap0(next Handler) Handler {
	return func(r *Req) string { return next(r) }
}

// Wrap1 calls the next step, which it is given as a function value.
func Wrap1(next Handler) Handler {
	return func(r *Req) string { return next(r) }
}

// Wrap2 calls the next step, which it is given as a function value.
func Wrap2(next Handler) Handler {
	return func(r *Req) string { return next(r) }
}

// Wrap3 calls the next step, which it is given as a function value.
func Wrap3(next Handler) Handler {
	return func(r *Req) string { return next(r) }
}

// Chain lays every wrapper over the handler.
func Chain(h Handler) Handler {
	return Wrap0(Wrap1(Wrap2(Wrap3(h))))
}

func H0(r *Req) string {
	lib.Sink(r.Q) // @sink(wc_real)
	return r.Q
}

func H1(r *Req) string {
	return "h1"
}

func H2(r *Req) string {
	lib.Sink(r.Q) // @sink(wc_real)
	return r.Q
}

func H3(r *Req) string {
	return "h3"
}

func H4(r *Req) string {
	lib.Sink(r.Q) // @sink(wc_real)
	return r.Q
}

func H5(r *Req) string {
	return "h5"
}

func H6(r *Req) string {
	lib.Sink(r.Q) // @sink(wc_real)
	return r.Q
}

func H7(r *Req) string {
	return "h7"
}

func H8(r *Req) string {
	lib.Sink(r.Q) // @sink(wc_real)
	return r.Q
}

func H9(r *Req) string {
	return "h9"
}

// Run gives the request, which is the source, to every handler behind the wrappers.
func Run() {
	r := &Req{Q: lib.Source()} // @source(wc_real)
	Chain(H0)(r)
	Chain(H1)(r)
	Chain(H2)(r)
	Chain(H3)(r)
	Chain(H4)(r)
	Chain(H5)(r)
	Chain(H6)(r)
	Chain(H7)(r)
	Chain(H8)(r)
	Chain(H9)(r)
}
