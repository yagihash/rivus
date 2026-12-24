// Package atomic_box is a cell of the zoo.
//
// @cell(F/state/atomic-box)
// @shape: a value is stored in a box of the standard library (atomic.Pointer, sync.Pool) and loaded from it
package atomic_box

import (
	"sync"
	"sync/atomic"

	"zoo/mark"
)

func init() {
	mark.Case("F/state/atomic-box/vuln", vuln)
	mark.Case("F/state/atomic-box/fixed", fixed)
	mark.Case("F/state/atomic-box/decoy", decoy)
}

func vuln() { // @vuln
	u := mark.Src("state-atomic-box-vuln") // @source(state-atomic-box-vuln)
	var p, q, r atomic.Pointer[string]
	p.Store(&u)
	q.Swap(p.Load())
	r.CompareAndSwap(nil, q.Load())
	var pool sync.Pool
	var v any
	for v == nil { // Get may not return what was just put (-race drops some on purpose)
		pool.Put(*r.Load())
		v = pool.Get()
	}
	mark.SinkCmd(v.(string)) // @sink(state-atomic-box-vuln)
}

func fixed() { // @fixed
	u := mark.CleanCmd(mark.Src("state-atomic-box-fixed"))
	var p atomic.Pointer[string]
	p.Store(&u)
	var pool sync.Pool
	var v any
	for v == nil { // Get may not return what was just put (-race drops some on purpose)
		pool.Put(*p.Load())
		v = pool.Get()
	}
	mark.SinkCmd(v.(string)) // @sink(none)
}

func decoy() { // @decoy
	u := mark.Src("state-atomic-box-decoy") // @source(state-atomic-box-decoy)
	c := "constant"
	var a, b atomic.Pointer[string]
	a.Store(&u)
	b.Store(&c)
	mark.SinkCmd(*b.Load()) // @sink(none) @nosink(state-atomic-box-decoy)
	mark.SinkSQL(*a.Load()) // @sink(state-atomic-box-decoy)
}
