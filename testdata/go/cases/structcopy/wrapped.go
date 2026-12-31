package structcopy

import "example.com/cases/lib"

// A copy that is put into another object before it is handed back: the pointers inside it are still those of the original,
// and a field of the copy of its own is not.

type wrapper struct{ in *record }

func wrapCopy(q *record) *wrapper {
	a := *q
	return &wrapper{in: &a}
}

func wrapCopyInPointers(q *record) []*record {
	a := *q
	return []*record{&a}
}

func wrapCopyInValues(q *record) []record { return []record{*q} }

func WrappedCopy() {
	q, other := newRecord(), newRecord()
	h := wrapCopy(q)
	h.in.first.v = lib.Source() // @source(w1)
	lib.Sink(q.first.v)         // @sink(w1)
	lib.Sink(q.second.v)
	lib.Sink(other.first.v)
	h.in.name = lib.Source()
	lib.Sink(q.name)
}

func WrappedCopyInPointers() {
	q, other := newRecord(), newRecord()
	h := wrapCopyInPointers(q)
	h[0].first.v = lib.Source() // @source(w2)
	lib.Sink(q.first.v)         // @sink(w2)
	lib.Sink(q.second.v)
	lib.Sink(other.first.v)
	h[0].name = lib.Source()
	lib.Sink(q.name)
}

func WrappedCopyInValues() {
	q, other := newRecord(), newRecord()
	h := wrapCopyInValues(q)
	h[0].first.v = lib.Source() // @source(w3)
	lib.Sink(q.first.v)         // @sink(w3)
	lib.Sink(q.second.v)
	lib.Sink(other.first.v)
	h[0].name = lib.Source()
	lib.Sink(q.name)
}

// The elements of a literal are not told apart: each may be a copy of either original.

func wrapTwo(p, q *record) []record { return []record{*p, *q} }

func WrappedTwoValues() {
	p, q, other := newRecord(), newRecord(), newRecord()
	h := wrapTwo(p, q)
	h[1].first.v = lib.Source() // @source(w4)
	lib.Sink(p.first.v)         // @sink(w4)
	lib.Sink(q.first.v)         // @sink(w4)
	lib.Sink(other.first.v)
}

// The original is held by pointer in the parameter.

func wrapThrough(h *wrapping) []*record {
	a := *h.in
	return []*record{&a}
}

func WrappedCopyThroughAParameter() {
	q := newRecord()
	l := wrapThrough(&wrapping{in: q})
	l[0].first.v = lib.Source() // @source(w5)
	lib.Sink(q.first.v)         // @sink(w5)
	lib.Sink(q.second.v)
}

// A clone of the elements of a list says nothing of which element of the original each element of the clone is a copy of.

func cloneRecords(rs []*record) []record {
	out := make([]record, len(rs))
	for i, r := range rs {
		out[i] = *r
	}
	return out
}

func ClonedElements() {
	p, q := newRecord(), newRecord()
	h := cloneRecords([]*record{p, q})
	h[0].first.v = lib.Source()
	lib.Sink(q.first.v)
}

// The same where the list or the array that holds the clone is in a field of the object that is handed back.

type records struct{ items []record }

func cloneIn(rs []*record) *records {
	out := make([]record, len(rs))
	for i, r := range rs {
		out[i] = *r
	}
	return &records{items: out}
}

func ClonedElementsInAField() {
	p, q := newRecord(), newRecord()
	h := cloneIn([]*record{p, q})
	h.items[0].first.v = lib.Source()
	lib.Sink(q.first.v)
}

type pointerArray struct{ items [2]*record }

func cloneInArray(rs []*record) *pointerArray {
	h := &pointerArray{}
	for i, r := range rs {
		a := *r
		h.items[i] = &a
	}
	return h
}

func ClonedElementsInAnArrayField() {
	p, q := newRecord(), newRecord()
	h := cloneInArray([]*record{p, q})
	h.items[0].first.v = lib.Source()
	lib.Sink(q.first.v)
}
