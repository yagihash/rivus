package wm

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

// Pass gives the object back as it got it; Next passes it on to Pass. Every caller below calls Next.
func Pass(m *W0) *W0 { return m }

func Next(m *W0) *W0 { return Pass(m) }

func Use0(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use1(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use2(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use3(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use4(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use5(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use6(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use7(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use8(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

func Use9(m *W0) {
	r := Next(m)
	lib.Sink(r.F0) // @sink(wm_real)
	lib.Sink(r.F1) // @sink(none)
}

// Run builds the object (the source is in two fields only) and hands it to every caller.
func Run() {
	w0 := &W0{}
	w1 := &W1{}
	w0.N = w1
	w2 := &W2{}
	w1.N = w2
	w0.F0 = lib.Source() // @source(wm_real)
	w2.F0 = lib.Source()
	Use0(w0)
	Use1(w0)
	Use2(w0)
	Use3(w0)
	Use4(w0)
	Use5(w0)
	Use6(w0)
	Use7(w0)
	Use8(w0)
	Use9(w0)
}
