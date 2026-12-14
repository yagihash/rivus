package api

import (
	"curated/sys"
	"curated/web"
)

// A global variable reached through a function that returns its address (`&slotG`): a write through the returned pointer
// is a write to the variable, so the other function that reads the variable sees it (`globalret-fn`). The control writes
// a value that is not from a source through the same function and reads it back (`ctlStore`, `ctlUse`: `@sink(none)`).

type slotT struct{ V string }

var slotG slotT

func slotPtr() *slotT {
	return &slotG
}

func slotStore(c *web.Context) {
	slotPtr().V = c.Query("globalret") // @source(globalret-fn)
}

func slotUse() {
	sys.Run(slotG.V) // @sink(globalret-fn)
}

var ctlG slotT

func ctlPtr() *slotT {
	return &ctlG
}

func ctlStore() {
	ctlPtr().V = "fixed"
}

func ctlUse() {
	sys.Run(ctlG.V) // @sink(none)
}
