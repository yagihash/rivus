package calleeloop

import "example.com/cases/lib"

// The flows through the calls of a function read from a slice, or received from a channel, of the function (the functions
// whose name ends in Ctrl have none): a slice that holds the closures of a loop does not tell which iteration's closure is
// read, so a flow through it has a container_element_imprecision note (the closure is taken with the values of every
// iteration: LoopCtrl is reported, with the note); a channel that one function is sent on has no note.

func LoopFlow() {
	src := lib.Source()
	var fs []func() string
	for i, v := 0, src; i < 2; i, v = i+1, "x" {
		fs = append(fs, func() string { return v })
	}
	lib.SinkAny(fs[0]())
}

func LoopCtrl() {
	src := lib.Source()
	var fs []func() string
	for i, v := 0, "x"; i < 2; i, v = i+1, src {
		fs = append(fs, func() string { return v })
	}
	lib.SinkAny(fs[0]())
}

func ChanFlow() {
	src := lib.Source()
	f := func() string { return src }
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	lib.SinkAny(g())
}

func ChanCtrl() {
	src := lib.Source()
	f := func() string { return "x" }
	g := func() string { return src }
	_ = g
	ch := make(chan func() string, 1)
	ch <- f
	h := <-ch
	lib.SinkAny(h())
}
