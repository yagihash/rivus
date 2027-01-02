package taint

import (
	"hash/maphash"
	"slices"
	"sync"
	"unsafe"
)

// The columns of elements that stay in the summaries are made one of each: the outputs of the analyses of a function with
// function values given (funcspec.go), and of like functions, hold the same elements many times over. Two columns are the
// same when their elements are, field by field and in the same order.
//
// A column in the table is never written: it is held by summaries that may be read at the same time. Whoever changes the
// elements of a summary (joinSummaries, widen, absorbWhole, a summary that is applied) builds a column of its own, and the
// table has each column at exactly its length, so an append to it makes a new array too.

// elemTable is the set of the columns that the summaries hold: a hash table (open addressing) of the arrays themselves,
// which costs two words for each slot.
type elemTable struct {
	mu    sync.Mutex
	slots []elemColumn
	n     int
}

// elemColumn is a column of the table: its first element, its length and its hash; first is nil in an empty slot.
type elemColumn struct {
	first *OutElem
	n     uint32
	h     uint32
}

func (c elemColumn) elems() []OutElem { return unsafe.Slice(c.first, c.n) }

var elemSeed = maphash.MakeSeed()

// share has each output of the summary hold the column of the table that is the same as its own, which is put there when
// there is none. The ropes of the elements are those of the ropeTable already, so equal steps are one node and are compared
// by the pointer. The summary is not read by another goroutine yet.
func (t *elemTable) share(sum *Summary) {
	for i := range sum.Outputs {
		if col := sum.Outputs[i].Elems; len(col) > 0 {
			sum.Outputs[i].Elems = t.column(col, hashColumn(col))
		}
	}
}

// drop forgets the table (the columns stay where they are held): no summary is made after it.
func (t *elemTable) drop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.slots, t.n = nil, 0
}

// column is the column of the table that is the same as col, which col (or a copy of it of its length) becomes when there
// is none.
func (t *elemTable) column(col []OutElem, h uint32) []OutElem {
	t.mu.Lock()
	defer t.mu.Unlock()
	if 4*(t.n+1) > 3*len(t.slots) {
		t.grow()
	}
	mask := uint32(len(t.slots) - 1)
	i := h & mask
	for ; t.slots[i].first != nil; i = (i + 1) & mask {
		if c := t.slots[i]; c.h == h && slices.EqualFunc(c.elems(), col, sameOutElem) {
			return c.elems()
		}
	}
	if cap(col) != len(col) {
		out := make([]OutElem, len(col))
		copy(out, col)
		col = out
	}
	t.slots[i] = elemColumn{first: &col[0], n: uint32(len(col)), h: h}
	t.n++
	return col
}

func (t *elemTable) grow() {
	old := t.slots
	t.slots = make([]elemColumn, max(2*len(old), 1<<10))
	mask := uint32(len(t.slots) - 1)
	for _, c := range old {
		if c.first == nil {
			continue
		}
		i := c.h & mask
		for t.slots[i].first != nil {
			i = (i + 1) & mask
		}
		t.slots[i] = c
	}
}

// hashColumn hashes the fields of the elements that tell most columns apart; sameOutElem compares all of them.
func hashColumn(col []OutElem) uint32 {
	h := uint32(len(col))
	for i := range col {
		el := &col[i]
		h = mixHash(h, uint32(maphash.Comparable(elemSeed, elemRec{el.E, el.Steps, el.Lead})))
		for _, g := range el.Guards {
			h = mixHash(h, uint32(maphash.String(elemSeed, g.Cond)))
		}
		for _, name := range el.CutNames {
			h = mixHash(h, uint32(maphash.String(elemSeed, name)))
		}
	}
	return h
}

type elemRec struct {
	e           Elem
	steps, lead *rope
}

// sameOutElem compares all the fields of two elements. The lists are compared by their entries (none is the same whether it
// is nil or not), the ropes by the pointer.
func sameOutElem(a, b OutElem) bool {
	return a.E == b.E && a.Steps == b.Steps && a.Lead == b.Lead && a.KeepShape == b.KeepShape && a.Flat == b.Flat && a.mark == b.mark &&
		slices.Equal(a.CutNames, b.CutNames) && slices.EqualFunc(a.Guards, b.Guards, sameGuard)
}

func sameGuard(a, b Guard) bool {
	return a.Func == b.Func && a.Cond == b.Cond && a.Polarity == b.Polarity && a.fn == b.fn && a.pos == b.pos &&
		a.block == b.block && a.cond == b.cond && a.k == b.k && slices.Equal(a.Params, b.Params) &&
		sameGuardCall(a.Call, b.Call) && sameDispatch(a.disp, b.disp)
}

func sameGuardCall(a, b *GuardCall) bool {
	if a == b {
		return true
	}
	return a != nil && b != nil && a.Caller == b.Caller && a.Snippet == b.Snippet && slices.Equal(a.Args, b.Args) &&
		a.fn == b.fn && a.instr == b.instr && a.pos == b.pos
}

func sameDispatch(a, b *dispatchSpec) bool {
	if a == b {
		return true
	}
	return a != nil && b != nil && a.recv == b.recv && a.field == b.field && a.captured == b.captured && a.boundBy == b.boundBy && a.bound == b.bound && a.fnID == b.fnID && a.env == b.env &&
		slices.Equal(a.all, b.all) && slices.Equal(a.heirs, b.heirs) && slices.Equal(a.ids, b.ids)
}
