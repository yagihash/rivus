// Package nilpass: a function that takes its own value where a caller gives none (`if p == nil { p = d.p }`). A caller
// that gives a value which is not nil has no flow of the function's own value: a function whose name ends in F has a flow,
// one that ends in C has none.
package nilpass

import (
	"slices"

	"example.com/cases/lib"
)

type doc struct {
	name *string
}

func (d doc) with(name *string) doc {
	if name == nil {
		name = d.name
	}
	return doc{name: name}
}

// the comparison the other way round, and a variable beside the parameter
func (d doc) pick(name *string) doc {
	out := d.name
	if nil != name {
		out = name
	} else {
		out = d.name
	}
	return doc{name: out}
}

// what is given decides whether the function's own name is taken
func (d doc) of(f func() string) string {
	if f == nil {
		return *d.name
	}
	return "given"
}

func (d doc) from(m map[string]int) string {
	if m == nil {
		return *d.name
	}
	return "given"
}

// relay and relay2 only pass name on, one and two calls away from the comparison
func relay(d doc, name *string) doc  { return d.with(name) }
func relay2(d doc, name *string) doc { return relay(d, name) }

var shared *string

func maybe() *string { return shared }

func GivenC() {
	s := lib.Source()
	editor := "editor"
	lib.SinkAny(*doc{name: &s}.with(&editor).name)
}

func OtherOrderC() {
	s := lib.Source()
	editor := "editor"
	lib.SinkAny(*doc{name: &s}.pick(&editor).name)
}

func RelayedC() {
	s := lib.Source()
	editor := "editor"
	lib.SinkAny(*relay2(doc{name: &s}, &editor).name)
}

func FunctionC() {
	s := lib.Source()
	lib.SinkAny(doc{name: &s}.of(lib.Source))
}

func ClosureC() {
	s := lib.Source()
	x := "x"
	lib.SinkAny(doc{name: &s}.of(func() string { return x }))
}

func MapC() {
	s := lib.Source()
	lib.SinkAny(doc{name: &s}.from(map[string]int{}))
}

func NoFunctionF() {
	s := lib.Source()
	lib.SinkAny(doc{name: &s}.of(nil))
}

func NilF() {
	s := lib.Source()
	lib.SinkAny(*doc{name: &s}.with(nil).name)
}

func RuntimeF() {
	s := lib.Source()
	lib.SinkAny(*doc{name: &s}.with(maybe()).name)
}

// the zero value of a variable is nil
func ZeroF() {
	s := lib.Source()
	var none *string
	lib.SinkAny(*doc{name: &s}.with(none).name)
}

func RelayedRuntimeF() {
	s := lib.Source()
	lib.SinkAny(*relay2(doc{name: &s}, maybe()).name)
}

// the parameter is replaced before it is compared: what the caller gave says nothing
func (d doc) replaced(name *string) doc {
	name = maybe()
	if name == nil {
		name = d.name
	}
	return doc{name: name}
}

func ReplacedF() {
	s := lib.Source()
	editor := "editor"
	lib.SinkAny(*doc{name: &s}.replaced(&editor).name)
}

// a closure may write the parameter before it is compared
func (d doc) cleared(name *string) doc {
	func() { name = nil }()
	if name == nil {
		name = d.name
	}
	return doc{name: name}
}

func ClearedF() {
	s := lib.Source()
	editor := "editor"
	lib.SinkAny(*doc{name: &s}.cleared(&editor).name)
}

// one call gives a value and another none: each has its own analysis
func BothF() {
	s := lib.Source()
	editor := "editor"
	d := doc{name: &s}
	d.with(&editor)
	lib.SinkAny(*d.with(nil).name)
}

// a callback is given an element of the slice, which no instruction here wrote: nothing is known of it
func ElementF() {
	s := lib.Source()
	names := []*string{&s}
	slices.SortFunc(names, func(a, b *string) int {
		if a == nil {
			a = b
		}
		lib.SinkAny(*a)
		return 0
	})
}
