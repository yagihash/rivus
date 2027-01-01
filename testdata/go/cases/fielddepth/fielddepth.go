// Package fielddepth is the depth of the access paths of a Go project: a function that reaches no recursive component tells
// fields apart down to the fifth step; a component of two functions or more, and what calls into it, down to the third.
package fielddepth

import "example.com/cases/lib"

type Leaf struct{ a, b string }

type L3 struct{ leaf Leaf }

type L2 struct{ in L3 }

type L1 struct{ mid L2 }

type L0 struct{ top L1 }

// Four steps in one function: b is not what was written.
func Four() {
	var v L1
	v.mid.in.leaf.a = lib.Source() // @source(four)
	lib.Sink(v.mid.in.leaf.a)      // @sink(four)
	lib.Sink(v.mid.in.leaf.b)      // @sink(none)
}

// Five steps.
func Five() {
	var v L0
	v.top.mid.in.leaf.a = lib.Source() // @source(five)
	lib.Sink(v.top.mid.in.leaf.a)      // @sink(five)
	lib.Sink(v.top.mid.in.leaf.b)      // @sink(none)
}

type L00 struct{ over L0 }

// Six steps are cut at five: the fields mix.
func Six() {
	var v L00
	v.over.top.mid.in.leaf.a = lib.Source() // @source(six)
	lib.Sink(v.over.top.mid.in.leaf.b)      // @sink(six)
}

func fill(v *L1, s string) { v.mid.in.leaf.a = s }

// Across functions.
func Call() {
	var v L1
	fill(&v, lib.Source())    // @source(call)
	lib.Sink(v.mid.in.leaf.a) // @sink(call)
	lib.Sink(v.mid.in.leaf.b) // @sink(none)
}

// A function that only calls itself is no cycle of two.
func Self(n int) {
	var v L1
	v.mid.in.leaf.a = lib.Source() // @source(self)
	lib.Sink(v.mid.in.leaf.a)      // @sink(self)
	lib.Sink(v.mid.in.leaf.b)      // @sink(none)
	if n > 0 {
		Self(n - 1)
	}
}

// ping and pong call each other: cut at three, so the read of b finds a.
func ping(n int) {
	var v L1
	v.mid.in.leaf.a = lib.Source() // @source(ping)
	lib.Sink(v.mid.in.leaf.b)      // @sink(ping)
	if n > 0 {
		pong(n - 1)
	}
}

func pong(n int) { ping(n) }

// A caller of the caller of the cycle is cut at three too.
func Outer() {
	var v L1
	v.mid.in.leaf.a = lib.Source() // @source(outer)
	lib.Sink(v.mid.in.leaf.b)      // @sink(outer)
	inner()
}

func inner() { pong(1) }
