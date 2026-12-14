// Package dynkeepshape: a record put into a slice through an interface method. A call through an interface has one summary per
// candidate. The note of the dynamic call is on the hops of a wrapper's summary (put, first), and does not take the shape
// of the record from it: the fields of the record stay apart with two candidates that copy it, and with one of them
// that carries it through a function with no model.
package dynkeepshape

import "example.com/cases/lib"

type Ledger interface {
	Put(r lib.Req)
	All() []lib.Req
}

// exactA and exactB copy the record whole, field by field.
type exactA struct{ rows []lib.Req }

func (l *exactA) Put(r lib.Req)  { l.rows = append(l.rows, r) }
func (l *exactA) All() []lib.Req { return l.rows }

type exactB struct{ rows []lib.Req }

func (l *exactB) Put(r lib.Req)  { l.rows = append(l.rows, r) }
func (l *exactB) All() []lib.Req { return l.rows }

// opaque carries the record through a function that has no model.
type opaque struct{ rows []lib.Req }

func (l *opaque) Put(r lib.Req)  { l.rows = append(l.rows, lib.OpaqueRewrite(r)) }
func (l *opaque) All() []lib.Req { return l.rows }

func pickExact(n int) Ledger {
	if n > 0 {
		return &exactA{}
	}
	return &exactB{}
}

func pickMixed(n int) Ledger {
	if n > 0 {
		return &exactA{}
	}
	return &opaque{}
}

// put and first wrap the calls, so that their summaries (not only the calls) have the note of the dynamic call on their hops.
func put(l Ledger, r lib.Req) { l.Put(r) }

func first(l Ledger) lib.Req { return l.All()[0] }

// BothKeepF: both candidates keep the shape: the field that was put is found, the other is not.
func BothKeepF(n int) {
	l := pickExact(n)
	put(l, lib.Req{Q: lib.Source(), Meta: "fixed"}) // @source(bothkeep)
	{
		r := first(l)
		lib.Sink(r.Q)    // @sink(bothkeep)
		lib.Sink(r.Meta) // @sink(none)
	}
}

// MixedF: one candidate carries the record through a function with no model: the field that was put is found, and the other
// one is still not (each candidate has its own summary, applied on its own).
func MixedF(n int) {
	l := pickMixed(n)
	put(l, lib.Req{Q: lib.Source(), Meta: "fixed"}) // @source(mixed)
	{
		r := first(l)
		lib.Sink(r.Q)    // @sink(mixed)
		lib.Sink(r.Meta) // @sink(none)
	}
}
