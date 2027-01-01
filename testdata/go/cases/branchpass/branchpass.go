// Package branchpass: a constant that decides a branch is given through functions that only pass it on. The source is given
// to one side of the branch: a function whose name ends in F has a flow, one that ends in C has none.
package branchpass

import "example.com/cases/lib"

type index struct{ stem, low string }

func (x *index) terms(f string) string {
	a := x.stem
	switch f {
	case "tags":
		a = x.low
	}
	return a
}

type out interface{ put(string) }

// suggest and suggest2 only pass f on, one and two calls away from the branch.
func suggest(x *index, o out, f string) { o.put(x.terms(f)) }

func suggest2(x *index, o out, f string) {
	g := f
	suggest(x, o, g)
}

type otherArm struct{}

func (otherArm) put(v string) { lib.SinkAny(v) }

// the source is in the side that "terms" does not take
func OtherArmC() {
	suggest(&index{stem: "k", low: lib.Source()}, otherArm{}, "terms")
}

func TwoCallsAwayC() {
	x := &index{stem: "k", low: lib.Source()}
	lib.SinkAny(relay2(x, "terms"))
}

func relay(x *index, f string) string  { return x.terms(f) }
func relay2(x *index, f string) string { return relay(x, f) }

// the same constant takes the side with the source
func SameSideF() {
	lib.SinkAny(relay2(&index{stem: lib.Source(), low: "k"}, "terms"))
}

// the other constant
func OtherConstF() {
	lib.SinkAny(relay2(&index{stem: "k", low: lib.Source()}, "tags"))
}

// each call has the analysis of its own constant
func TwoConstantsF() {
	x := &index{stem: "k", low: lib.Source()}
	relay(x, "terms")
	lib.SinkAny(relay(x, "tags"))
}

var mode string

func RuntimeF() {
	lib.SinkAny(relay2(&index{stem: "k", low: lib.Source()}, mode))
}

// the name is changed before it is passed on
func changed(x *index, f string) string { return x.terms(f + mode) }

func ChangedF() {
	lib.SinkAny(changed(&index{stem: "k", low: lib.Source()}, "terms"))
}

func sometimes(x *index, f string) string {
	if mode != "" {
		f = "tags"
	}
	return x.terms(f)
}

func SometimesChangedF() {
	lib.SinkAny(sometimes(&index{stem: "k", low: lib.Source()}, "terms"))
}

func byClosure(x *index, f string) string {
	set := func() { f = "tags" }
	set()
	return x.terms(f)
}

func ChangedByClosureF() {
	lib.SinkAny(byClosure(&index{stem: "k", low: lib.Source()}, "terms"))
}

// a function that branches on the name it also passes on
func both(x *index, f string) string {
	if f == "low" {
		return x.low
	}
	return relay(x, f)
}

func BothC() {
	lib.SinkAny(both(&index{stem: "k", low: lib.Source()}, "terms"))
}

func BothF() {
	lib.SinkAny(both(&index{stem: "k", low: lib.Source()}, "low"))
}

// the method is called as a function value, with a name of the run
func apply(get func(string) string) string { return get(mode) }

func FuncValueF() {
	x := &index{stem: "k", low: lib.Source()}
	lib.SinkAny(apply(x.terms))
}
