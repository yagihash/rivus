// A value kept only because something may panic before it is overwritten is noted (possible_panic); one that a return or a
// panic statement leaves with is not.
package deferread

import "example.com/cases/lib"

type pair struct{ v, w string }

var global string

func CallBetweenN(cond func() bool) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(noteCall)
	s = lib.Source()               // @source(noteCall)
	if cond() {
		_ = s
	}
	s = "k"
}

// returns before the overwrite, after a call
func CallAndReturnN(cond func() bool) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(noteCallAndReturn)
	s = lib.Source()               // @source(noteCallAndReturn)
	if cond() {
		return
	}
	s = "k"
}

func PanicStatementN(cond func() bool) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(notePanic)
	s = lib.Source()               // @source(notePanic)
	if cond() {
		panic("stop")
	}
	s = "k"
}

// nothing overwrites it: there is no overwrite for the call to come before
func NeverOverwrittenN(f func()) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(noteNever)
	s = lib.Source()               // @source(noteNever)
	for {
		f()
	}
}

// the value comes in as a parameter, and the caller has the source
func heldParam(v string, f func()) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(noteParam)
	s = v
	f()
	s = "k"
}

func ParamN(f func()) {
	heldParam(lib.Source(), f) // @source(noteParam)
}

func returnedParam(v string, c bool) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(noteParamReturn)
	s = v
	if c {
		return
	}
	s = "k"
}

func ParamReturnN(c bool) {
	returnedParam(lib.Source(), c) // @source(noteParamReturn)
}

// the sink is in a function that the closure calls
func sinkIt(v string) {
	lib.Sink(v) // @sink(noteHelper)
}

func HelperN(f func()) {
	s := "x"
	defer func() { sinkIt(s) }()
	s = lib.Source() // @source(noteHelper)
	f()
	s = "k"
}

// the closure writes it to a package variable that is read later
func GlobalN(f func()) {
	s := "x"
	defer func() { global = s }()
	s = lib.Source() // @source(noteGlobal)
	f()
	s = "k"
}

func ReadGlobalN() {
	lib.Sink(global) // @sink(noteGlobal)
}

// the struct is read whole: one field is left with on a return, so the value gets to the sink whatever panics
func TwoCellsN(c bool, f func()) {
	var p pair
	defer func() { lib.SinkAny(p) }() // @sink(noteTwoCells)
	v := lib.Source()                 // @source(noteTwoCells)
	p.v = v
	f()
	p.v = "k"
	p.w = v
	if c {
		return
	}
	p.w = "k"
}

type inn struct{ v, w string }
type outer struct {
	in inn
	z  string
}

// the same value in two cells of an output that keeps its shape: one is read on a normal return, so no panic is needed
func twoCellsShape(f func()) (res string) {
	var w outer
	lib.FillAny(&w) // @source(noteShapeTwoCells)
	v := w
	var o outer
	defer func() { res = o.in.v }()
	o = v
	f()
	o = outer{}
	o.in = v.in
	return
}

func ShapeTwoCellsN(f func()) {
	lib.Sink(twoCellsShape(f)) // @sink(noteShapeTwoCells)
}

// the same without the last store: every return comes after the overwrite
func oneCellShape(f func()) (res string) {
	var w outer
	lib.FillAny(&w) // @source(noteShapeOneCell)
	v := w
	var o outer
	defer func() { res = o.in.v }()
	o = v
	f()
	o = outer{}
	return
}

func ShapeOneCellN(f func()) {
	lib.Sink(oneCellShape(f)) // @sink(noteShapeOneCell)
}
