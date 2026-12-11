// Package recpath: a struct that goes through a function that returns its parameter, and a field of the result is read.
// A function whose name ends in F has a flow (the field that is read is the one that holds the source); one that ends in C
// has none (another field is read). KNOWN FALSE POSITIVE: IdOtherC and IdPtrOtherC have a finding today, because the
// application of the summary of a function that returns its parameter does not keep the path of the field.
package recpath

import "example.com/cases/lib"

type Rec struct{ Name, Tag string }

func id(r Rec) Rec { return r }

func idp(r *Rec) *Rec { return r }

// DirectOtherC does not go through a function.
func DirectOtherC() {
	r := Rec{Name: lib.Source(), Tag: "b"}
	lib.Sink(r.Tag)
}

// IdNameF reads the field that holds the source.
func IdNameF() {
	r := id(Rec{Name: lib.Source(), Tag: "b"})
	lib.Sink(r.Name)
}

// IdOtherC reads the other field.
func IdOtherC() {
	r := id(Rec{Name: lib.Source(), Tag: "b"})
	lib.Sink(r.Tag)
}

// IdPtrNameF is the same through a pointer.
func IdPtrNameF() {
	r := idp(&Rec{Name: lib.Source(), Tag: "b"})
	lib.Sink(r.Name)
}

// IdPtrOtherC is the same through a pointer.
func IdPtrOtherC() {
	r := idp(&Rec{Name: lib.Source(), Tag: "b"})
	lib.Sink(r.Tag)
}
