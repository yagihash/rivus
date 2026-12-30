// Package namedfield: a function that picks a field by the name it is given is analysed with the constant of a call
// (internal/taint/funcspec_branch.go). A name that is not a constant keeps every arm.
package namedfield

import "example.com/cases/lib"

type M struct{ o, m string }

func (x *M) Set(n, v string) {
	switch n {
	case "o":
		x.o = v
	case "m":
		x.m = v
	}
}

func (x *M) Get(n string) string {
	switch n {
	case "o":
		return x.o
	case "m":
		return x.m
	}
	return ""
}

func OtherName() {
	x := &M{}
	x.Set("o", lib.Source())
	x.Set("m", "c")
	lib.Sink(x.Get("m")) // @sink(none)
}

func SameName() {
	x := &M{}
	x.Set("o", lib.Source()) // @source(same)
	x.Set("m", "c")
	lib.Sink(x.Get("o")) // @sink(same)
}

func DynamicName(n string) {
	x := &M{}
	x.Set(n, lib.Source()) // @source(dyn)
	lib.Sink(x.Get("m"))   // @sink(dyn)
}

func DynamicRead(n string) {
	x := &M{}
	x.Set("o", lib.Source()) // @source(dynr)
	lib.Sink(x.Get(n))       // @sink(dynr)
}

type F struct{ n *M }

func (f *F) set(n, v string)     { f.n.Set(n, v) }
func (f *F) get(n string) string { return f.n.Get(n) }

func ViaSameName() {
	f := &F{&M{}}
	f.set("o", lib.Source()) // @source(via)
	lib.Sink(f.get("o"))     // @sink(via)
}

func (x *M) IfGet(n string) string {
	if n == "o" {
		return x.o
	}
	return x.m
}

func IfOtherName() {
	x := &M{o: lib.Source()}
	lib.Sink(x.IfGet("m")) // @sink(none)
}

func IfSameName() {
	x := &M{o: lib.Source()} // @source(if)
	lib.Sink(x.IfGet("o"))   // @sink(if)
}

// Two names in one case, and a default arm: each takes the arm it names.
func (x *M) Put(n, v string) {
	switch n {
	case "o", "other":
		x.o = v
	default:
		x.m = v
	}
}

func SecondName() {
	x := &M{}
	x.Put("other", lib.Source()) // @source(second)
	lib.Sink(x.o)                // @sink(second)
	lib.Sink(x.m)                // @sink(none)
}

func DefaultArm() {
	x := &M{}
	x.Put("z", lib.Source()) // @source(def)
	lib.Sink(x.o)            // @sink(none)
	lib.Sink(x.m)            // @sink(def)
}

// The parameter is written before the switch: the constant of the call does not decide it.
func (x *M) Rewritten(n, v string) {
	if v != "" {
		n = "m"
	}
	switch n {
	case "o":
		x.o = v
	case "m":
		x.m = v
	}
}

func WrittenParam() {
	x := &M{}
	x.Rewritten("o", lib.Source()) // @source(rew)
	lib.Sink(x.m)                  // @sink(rew)
}

// Written through its address, and by a closure.
func (x *M) Pointed(n, v string) {
	p := &n
	*p = "m"
	if n == "m" {
		x.m = v
	}
}

func (x *M) Closed(n, v string) {
	func() { n = "m" }()
	if n == "m" {
		x.m = v
	}
}

func PointedParam() {
	x := &M{}
	x.Pointed("o", lib.Source()) // @source(ptr)
	lib.Sink(x.m)                // @sink(ptr)
}

func ClosedParam() {
	x := &M{}
	x.Closed("o", lib.Source()) // @source(clo)
	lib.Sink(x.m)               // @sink(clo)
}

// A call with a constant beside one without: the latter keeps every arm.
func Mixed(n string) {
	a, b := &M{}, &M{}
	a.Set("o", lib.Source())
	b.Set(n, lib.Source()) // @source(mixed)
	lib.Sink(a.m)          // @sink(none)
	lib.Sink(b.m)          // @sink(mixed)
}
