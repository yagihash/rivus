// Package outparamfields: a function that hands a record back through a pointer parameter (not as a result) keeps the fields of
// the record apart, as one that returns it does.
package outparamfields

import "example.com/cases/lib"

type Pair struct {
	Key  string
	Name string
}

func fillWhole(out *Pair, in Pair) { *out = in }

func fillField(out *Pair, in Pair) { out.Key = in.Key }

func passBack(in Pair) Pair { return in }

// WholeF: the record that was written whole keeps its fields apart.
func WholeF() {
	var p Pair
	fillWhole(&p, Pair{Key: lib.Source(), Name: "fixed"}) // @source(whole)
	lib.Sink(p.Key)                                       // @sink(whole)
	lib.Sink(p.Name)                                      // @sink(none)
}

// FieldF: one field written back.
func FieldF() {
	var p Pair
	fillField(&p, Pair{Key: lib.Source(), Name: "fixed"}) // @source(field)
	lib.Sink(p.Key)                                       // @sink(field)
	lib.Sink(p.Name)                                      // @sink(none)
}

// ResultF: the same through a result, for comparison.
func ResultF() {
	p := passBack(Pair{Key: lib.Source(), Name: "fixed"}) // @source(result)
	lib.Sink(p.Key)                                       // @sink(result)
	lib.Sink(p.Name)                                      // @sink(none)
}

type Wrap struct {
	In    Pair
	Other string
}

func fillInner(out *Wrap, in Wrap) { out.In = in.In }

func fillPtr(out *Pair, in *Pair) { *out = *in }

func fillTwice(out *Pair, in Pair) { fillWhole(out, in) }

// InnerF: a record held in a field of the source goes to the same field of the destination.
func InnerF() {
	var w Wrap
	fillInner(&w, Wrap{In: Pair{Key: lib.Source(), Name: "fixed"}, Other: "fixed"}) // @source(inner)
	lib.Sink(w.In.Key)                                                              // @sink(inner)
	lib.Sink(w.In.Name)                                                             // @sink(none)
	lib.Sink(w.Other)                                                               // @sink(none)
}

// PtrF: the source is a pointer.
func PtrF() {
	var p Pair
	fillPtr(&p, &Pair{Key: lib.Source(), Name: "fixed"}) // @source(ptr)
	lib.Sink(p.Key)                                      // @sink(ptr)
	lib.Sink(p.Name)                                     // @sink(none)
}

// TwiceF: through two calls.
func TwiceF() {
	var p Pair
	fillTwice(&p, Pair{Key: lib.Source(), Name: "fixed"}) // @source(twice)
	lib.Sink(p.Key)                                       // @sink(twice)
	lib.Sink(p.Name)                                      // @sink(none)
}
