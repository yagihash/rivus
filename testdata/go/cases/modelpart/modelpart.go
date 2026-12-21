// Package modelpart: a model that writes a named part of a value (`to: arg0.value`, `to: result.value`, `to: result[].value`)
// holds the data in that part only; a model that reads the part (`from: recv.value`) sees it, one that reads another part does not.
package modelpart

import "example.com/cases/lib"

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
