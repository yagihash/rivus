// Package modelpart: a model that writes a named part of a value (`to: arg0.value`, `to: result.value`, `to: result[].value`)
// holds the data in that part only; a model that reads the part (`from: recv.value`) sees it, one that reads another part does not.
package modelpart

import (
	"errors"

	"example.com/cases/lib"
)

func ThroughArgument() {
	var e lib.PartErr
	lib.SetPart(&e, lib.Source()) // @source(arg)
	lib.Sink(e.PtrValue())        // @sink(arg)
}

func ThroughArgumentOtherPart() {
	var e lib.PartErr
	lib.SetPart(&e, lib.Source())
	lib.Sink(e.Text()) // @sink(none)
}

func ThroughResult() {
	e := lib.MakePart(lib.Source()) // @source(result)
	lib.Sink(e.Value())             // @sink(result)
}

func ThroughResultOtherPart() {
	e := lib.MakePart(lib.Source())
	lib.Sink(e.Text()) // @sink(none)
}

func ThroughResultCells() {
	es := lib.MakeParts(lib.Source()) // @source(cells)
	for _, e := range es {
		lib.Sink(e.Value()) // @sink(cells)
	}
}

func ThroughResultCellsOtherPart() {
	es := lib.MakeParts(lib.Source())
	for _, e := range es {
		lib.Sink(e.Text()) // @sink(none)
	}
}

// Control: what is written is not tainted.
func Clean() {
	e := lib.MakePart("a")
	lib.Sink(e.Value()) // @sink(none)
}

// The result is an interface: the part is found through a type assertion to the slice, and through errors.As.

func ThroughAssertion() {
	err := lib.Check(lib.Source()) // @source(assert)
	es := err.(lib.PartErrs)
	lib.Sink(es[0].Value()) // @sink(assert)
}

func ThroughAssertionOk() {
	err := lib.Check(lib.Source()) // @source(assertok)
	if es, ok := err.(lib.PartErrs); ok {
		for _, e := range es {
			lib.Sink(e.Value()) // @sink(assertok)
		}
	}
}

func ThroughSwitch() {
	switch es := lib.Check(lib.Source()).(type) { // @source(switch)
	case lib.PartErrs:
		lib.Sink(es[0].Value()) // @sink(switch)
	}
}

func ThroughAs() {
	err := lib.Check(lib.Source()) // @source(as)
	var es lib.PartErrs
	if errors.As(err, &es) {
		lib.Sink(es[0].Value()) // @sink(as)
	}
}

func check(v string) error { return lib.Check(v) }

func ThroughHelper() {
	es := check(lib.Source()).(lib.PartErrs) // @source(helper)
	lib.Sink(es[0].Value())                  // @sink(helper)
}

func ThroughAssertionOtherPart() {
	es := lib.Check(lib.Source()).(lib.PartErrs)
	lib.Sink(es[0].Text()) // @sink(none)
}

// The text of the error does not print the part.
func ErrorText() {
	err := lib.Check(lib.Source())
	lib.Sink(err.Error()) // @sink(none)
}
