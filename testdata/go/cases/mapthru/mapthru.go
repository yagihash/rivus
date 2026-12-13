// Package mapthru: a map that goes through a function (a summary) keeps its key and its value apart. The value is the
// source and the key is read (and the other way round): no flow. The first two shapes are the ones where the map goes
// out of a function by return, the third where a closure that captured it is returned.
package mapthru

import "example.com/cases/lib"

func id(m map[string]string) map[string]string { return m }

func ValueRangeKey() {
	s := lib.Source()
	m := map[string]string{"k": s}
	for k := range id(m) {
		lib.Sink(k) // @sink(none)
	}
}

func KeyRangeValue() {
	s := lib.Source()
	m := map[string]string{s: "v"}
	for _, v := range id(m) {
		lib.Sink(v) // @sink(none)
	}
}

func KeyRangeKey() {
	s := lib.Source() // @source(kk)
	m := map[string]string{s: "v"}
	for k := range id(m) {
		lib.Sink(k) // @sink(kk)
	}
}

func ValueRangeValue() {
	s := lib.Source() // @source(vv)
	m := map[string]string{"k": s}
	for _, v := range id(m) {
		lib.Sink(v) // @sink(vv)
	}
}

// Each closure has its own maker: the body of a closure is shared by everything that reads what the maker returns, and
// its call of yield reaches every function given to it (a different weakness).
func keysOf(m map[string]string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func ClosureValueKey() {
	s := lib.Source()
	m := map[string]string{"k": s}
	for k := range keysOf(m) {
		lib.Sink(k) // @sink(none)
	}
}

func keysOf2(m map[string]string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func ClosureKeyKey() {
	s := lib.Source() // @source(ck)
	m := map[string]string{s: "v"}
	for k := range keysOf2(m) {
		lib.Sink(k) // @sink(ck)
	}
}

func valuesOf(m map[string]string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for _, v := range m {
			if !yield(v) {
				return
			}
		}
	}
}

func ClosureKeyValue() {
	s := lib.Source()
	m := map[string]string{s: "v"}
	for v := range valuesOf(m) {
		lib.Sink(v) // @sink(none)
	}
}

func valuesOf2(m map[string]string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for _, v := range m {
			if !yield(v) {
				return
			}
		}
	}
}

func ClosureValueValue() {
	s := lib.Source() // @source(cv)
	m := map[string]string{"k": s}
	for v := range valuesOf2(m) {
		lib.Sink(v) // @sink(cv)
	}
}

type box struct {
	a string
	b string
}

func boxAsAny(b box) any { return b }

func FieldThroughInterface() {
	s := lib.Source() // @source(fi)
	b := box{a: s, b: "x"}
	any := boxAsAny(b)
	lib.Sink(any.(box).a) // @sink(fi)
}

func FieldThroughInterfaceOther() {
	s := lib.Source()
	b := box{a: s, b: "x"}
	any := boxAsAny(b)
	lib.Sink(any.(box).b) // @sink(none)
}

func boxBytes(b box) []byte { return []byte(b.a) }

func FieldThroughBytes() {
	s := lib.Source() // @source(fb)
	b := box{a: s, b: "x"}
	lib.Sink(string(boxBytes(b))) // @sink(fb)
}

func FieldThroughBytesOther() {
	s := lib.Source()
	b := box{a: s, b: "x"}
	lib.Sink(string(boxBytes(box{a: b.b}))) // @sink(none)
}
