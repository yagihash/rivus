package lenshape

import "example.com/cases/lib"

type rec struct {
	name string
	id   string
}

// len of a slice whose element holds the input in a field.
func ViaFieldOfElem() {
	rs := []rec{{name: lib.Source()}}
	lib.SinkAny(len(rs))
}

// The number is stored in a struct next to a clean field; the clean field stays clean.
type stat struct {
	n int
	s string
}

func NumberNextToClean() {
	rs := []rec{{name: lib.Source()}}
	st := stat{n: len(rs), s: "c"}
	lib.SinkAny(st.s)
}

func NumberItself() {
	rs := []rec{{name: lib.Source()}}
	st := stat{n: len(rs), s: "c"}
	lib.SinkAny(st.n)
}

// Map of slices.
func ViaMap() {
	m := map[string][]string{"k": {lib.Source()}}
	lib.SinkAny(len(m["k"]))
	lib.SinkAny(len(m))
}

func Control() {
	_ = lib.Source()
	rs := []rec{{name: "c"}}
	lib.SinkAny(len(rs))
}

// cap, like len, hands the taint of its argument to the number.
func CapViaFieldOfElem() {
	rs := []rec{{name: lib.Source()}}
	lib.SinkAny(cap(rs))
}

func CapNumberNextToClean() {
	rs := []rec{{name: lib.Source()}}
	st := stat{n: cap(rs), s: "c"}
	lib.SinkAny(st.s)
}

func CapNumberItself() {
	rs := []rec{{name: lib.Source()}}
	st := stat{n: cap(rs), s: "c"}
	lib.SinkAny(st.n)
}

func CapControl() {
	_ = lib.Source()
	rs := []rec{{name: "c"}}
	lib.SinkAny(cap(rs))
}
