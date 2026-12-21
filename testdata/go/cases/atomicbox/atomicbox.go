package atomicbox

import (
	"sync"
	"sync/atomic"

	"example.com/cases/lib"
)

// What is stored in a std box (atomic.Pointer, sync.Pool)
// is what the load or the get of the same box gives back. A constant put
// into the same box stays quiet.

var ptr atomic.Pointer[string]

func PointerStore() {
	u := lib.Source() // @source(atomicbox_ptr)
	ptr.Store(&u)
	lib.Sink(*ptr.Load()) // @sink(atomicbox_ptr)
}

var ptrSwap atomic.Pointer[string]

func PointerSwap() {
	u := lib.Source() // @source(atomicbox_pswap)
	old := ptrSwap.Swap(&u)
	_ = old
	lib.Sink(*ptrSwap.Load()) // @sink(atomicbox_pswap)
}

var ptrCas atomic.Pointer[string]

func PointerCAS() {
	u := lib.Source() // @source(atomicbox_pcas)
	ptrCas.CompareAndSwap(nil, &u)
	lib.Sink(*ptrCas.Load()) // @sink(atomicbox_pcas)
}

var ptrConst atomic.Pointer[string]

func PointerConst() {
	c := "constant"
	ptrConst.Store(&c)
	lib.Sink(*ptrConst.Load()) // @sink(none)
}

// atomic.Value has no model row: its cache boxes (validator keeps one) made the analysis of a
// big dependency run out of its budget. What is stored is not carried to the load, and each
// call says so (unmodeled_library_call), so no finding is expected here (TestAtomicValueIsNoted).
func ValueStore() {
	var v atomic.Value
	v.Store(lib.Source())
	lib.Sink(v.Load().(string))
}

func ValueSwap() {
	var v atomic.Value
	v.Swap(lib.Source())
	lib.Sink(v.Load().(string))
}

func ValueConst() {
	var v atomic.Value
	v.Store("constant")
	lib.Sink(v.Load().(string)) // @sink(none)
}

func PoolPut() {
	p := sync.Pool{}
	p.Put(lib.Source())        // @source(atomicbox_pool)
	lib.Sink(p.Get().(string)) // @sink(atomicbox_pool)
}

func PoolConst() {
	p := sync.Pool{}
	p.Put("constant")
	lib.Sink(p.Get().(string)) // @sink(none)
}

func ValueCAS() {
	var v atomic.Value
	v.CompareAndSwap(nil, lib.Source())
	lib.Sink(v.Load().(string))
}
