// Package modelbare: a flow with `bare: true` does not read the named part (`#value`) of what it reads, and a function that only
// hands the value to such a flow keeps that for its callers; a flow without it reads the parts.
package modelbare

import "example.com/cases/lib"

func part() lib.PartErr {
	var e lib.PartErr
	lib.SetPart(&e, lib.Source()) // @source(part)
	return e
}

func BareRead() {
	e := part()
	lib.Sink(e.Msg()) // @sink(none)
}

func PlainRead() {
	e := part()
	lib.Sink(e.Whole()) // @sink(part)
}

func msg(e lib.PartErr) string { return e.Msg() }

func whole(e lib.PartErr) string { return e.Whole() }

// One helper between the part and the bare read: the summary of msg keeps the bare read.
func BareThroughHelper() {
	lib.Sink(msg(part())) // @sink(none)
}

func PlainThroughHelper() {
	lib.Sink(whole(part())) // @sink(part)
}

func twice(e lib.PartErr) string { return msg(e) }

func BareThroughTwoHelpers() {
	lib.Sink(twice(part())) // @sink(none)
}

// The function reads the same value both ways: the plain read finds the part.
func BothReads(e lib.PartErr) (string, string) { return e.Msg(), e.Whole() }

func BothReadsPlainFinds() {
	_, w := BothReads(part())
	lib.Sink(w) // @sink(part)
}

func BothReadsBareDoesNot() {
	b, _ := BothReads(part())
	lib.Sink(b) // @sink(none)
}

// The value itself (not a part) goes through a bare read.
func BareReadsTheValue() {
	var e lib.PartErr
	lib.Sink(msg(e)) // @sink(none)
}
