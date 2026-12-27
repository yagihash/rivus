// Package absorbreads: the summary of a function has, in one result, the whole of a parameter and a part of it that the whole
// does not read. Every function calls itself, so that it is solved twice and its summaries are joined; the function whose
// name ends in Inline does the same in the caller.
package absorbreads

import "example.com/cases/lib"

var again bool

func part() lib.PartErr {
	var e lib.PartErr
	lib.SetPart(&e, lib.Source()) // @source(part)
	return e
}

// A bare whole (e.Msg) and a part below a named step (e.Value).
func bareNamed(e lib.PartErr) string {
	if again {
		return bareNamed(e)
	}
	return e.Msg() + e.Value()
}

func BareNamed() {
	lib.Sink(bareNamed(part())) // @sink(part)
}

func BareNamedInline() {
	e := part()
	lib.Sink(e.Msg() + e.Value()) // @sink(part)
}

// A plain whole (e.Whole) reads the part itself.
func plainNamed(e lib.PartErr) string {
	if again {
		return plainNamed(e)
	}
	return e.Whole() + e.Value()
}

func PlainNamed() {
	lib.Sink(plainNamed(part())) // @sink(part)
}

func PlainNamedInline() {
	e := part()
	lib.Sink(e.Whole() + e.Value()) // @sink(part)
}

func parts() []lib.PartErr {
	return []lib.PartErr{part()}
}

// A bare whole of a slice ((error).Error, a bundled row) and a part below its elements, which reads the named parts.
func bareElem(es lib.PartErrs) string {
	if again {
		return bareElem(es)
	}
	var err error = es
	return err.Error() + es[0].Whole()
}

func BareElem() {
	lib.Sink(bareElem(parts())) // @sink(part)
}

func BareElemInline() {
	es := lib.PartErrs(parts())
	var err error = es
	lib.Sink(err.Error() + es[0].Whole()) // @sink(part)
}
