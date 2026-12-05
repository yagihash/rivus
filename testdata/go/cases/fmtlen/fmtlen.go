package fmtlen

import (
	"fmt"

	"example.com/cases/lib"
)

type box struct{ n string }

// String is called by fmt on a box; the model of fmt.Sprint carries what the box holds to the text.
func (b box) String() string { return string(make([]byte, len(b.n)&7)) }

// With -numeric-taint the length of a text made of the input is followed.
func ViaSprint() {
	x := lib.Source()
	t := box{n: x}
	s := fmt.Sprint(t)
	r := len(s)
	lib.SinkAny(r)
}

func ViaCap() {
	x := lib.Source()
	b := []byte(x)
	lib.SinkAny(cap(b))
}

// The input is not in the box: nothing flows.
func Control() {
	u := lib.Source()
	_ = u
	t := box{n: "c"}
	s := fmt.Sprint(t)
	lib.SinkAny(len(s))
}
