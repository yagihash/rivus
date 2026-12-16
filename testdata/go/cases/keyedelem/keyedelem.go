// Package keyedelem: the elements of a slice that a branch tells apart by a constant in a key field have a cell for each constant key
// (internal/taint/keyedelem.go).
package keyedelem

import "example.com/cases/lib"

type ent struct {
	key string
	v   string
}

// The element of the key "a" is read where the key is "a".
func Same() {
	es := []ent{{"a", lib.Source()}, {"b", "x"}} // @source(same)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(same)
}

func Other() {
	es := []ent{{"a", lib.Source()}, {"b", "x"}}
	out := "none"
	for _, e := range es {
		if e.key == "b" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
}

// A switch on the key, and a slice that a function was given.
func pick(es []ent) string {
	out := "none"
	for _, e := range es {
		switch e.key {
		case "a":
			out = e.v
		}
	}
	return out
}

func SwitchSame() {
	es := []ent{{"a", lib.Source()}, {"b", "x"}} // @source(sw)
	lib.Sink(pick(es))                           // @sink(sw)
}

func SwitchOther() {
	es := []ent{{"b", lib.Source()}, {"a", "x"}}
	lib.Sink(pick(es)) // @sink(none)
}

// An element appended with a constant key has the cell of its key.
func Appended() {
	var es []ent
	es = append(es, ent{"b", lib.Source()}) // @source(app)
	es = append(es, ent{"a", "x"})
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
	out = "none"
	for _, e := range es {
		if e.key == "b" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(app)
}

// An element whose key is not a constant is any key: it is seen where the branch holds for any constant.
func UnknownKey(k string) {
	es := []ent{{k, lib.Source()}, {"b", "x"}} // @source(unk)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(unk)
}

// An element stored at a constant index that is not a literal is any key.
func NotALiteral() {
	var es [2]ent
	e := ent{"b", lib.Source()} // @source(nl)
	e.key = "c"
	es[0] = e
	out := "none"
	for _, x := range es {
		if x.key == "c" {
			out = x.v
		}
	}
	lib.Sink(out) // @sink(nl)
}

type cent struct{ key, v string }

// A read of a constant index is not told by the key: the type has no cells (a write there would be missed).
func ConstIndex() {
	es := []cent{{"a", "x"}, {"b", "y"}}
	es[0].v = lib.Source() // @source(ci)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(ci)
}

// The key written after the element is made gives the cells up.
type moved struct{ key, v string }

func KeyWritten() {
	es := []moved{{"a", lib.Source()}, {"b", "x"}} // @source(kw)
	es[1].key = "a"
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(kw)
}
