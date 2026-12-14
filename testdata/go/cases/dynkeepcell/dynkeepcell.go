// Package dynkeepcell: where the threshold of maxDynamicKeepCell is. A wrapper puts many records through an interface method;
// the cell of the ledger holds one element for each record. With 16 the note of the dynamic call is plain and the fields of
// the record stay apart; with 17 it is not, and the field that was not put is found too.
package dynkeepcell

import "example.com/cases/lib"

type Ledger interface {
	Put(r lib.Req)
	All() []lib.Req
}

type exactA struct{ rows []lib.Req }

func (l *exactA) Put(r lib.Req)  { l.rows = append(l.rows, r) }
func (l *exactA) All() []lib.Req { return l.rows }

type exactB struct{ rows []lib.Req }

func (l *exactB) Put(r lib.Req)  { l.rows = append(l.rows, r) }
func (l *exactB) All() []lib.Req { return l.rows }

func pick(n int) Ledger {
	if n > 0 {
		return &exactA{}
	}
	return &exactB{}
}

func first(l Ledger) lib.Req { return l.All()[0] }

func put16(l Ledger, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, r10, r11, r12, r13, r14, r15 lib.Req) {
	l.Put(r0)
	l.Put(r1)
	l.Put(r2)
	l.Put(r3)
	l.Put(r4)
	l.Put(r5)
	l.Put(r6)
	l.Put(r7)
	l.Put(r8)
	l.Put(r9)
	l.Put(r10)
	l.Put(r11)
	l.Put(r12)
	l.Put(r13)
	l.Put(r14)
	l.Put(r15)
}

func put17(l Ledger, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, r10, r11, r12, r13, r14, r15, r16 lib.Req) {
	l.Put(r0)
	l.Put(r1)
	l.Put(r2)
	l.Put(r3)
	l.Put(r4)
	l.Put(r5)
	l.Put(r6)
	l.Put(r7)
	l.Put(r8)
	l.Put(r9)
	l.Put(r10)
	l.Put(r11)
	l.Put(r12)
	l.Put(r13)
	l.Put(r14)
	l.Put(r15)
	l.Put(r16)
}

func Cell16F(n int) {
	l := pick(n)
	put16(l, lib.Req{Q: lib.Source(), Meta: "fixed"}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}) // @source(cell16)
	{
		r := first(l)
		lib.Sink(r.Q)    // @sink(cell16)
		lib.Sink(r.Meta) // @sink(none)
	}
}

func Cell17(n int) {
	l := pick(n)
	put17(l, lib.Req{Q: lib.Source(), Meta: "fixed"}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}, lib.Req{}) // @source(cell17)
	{
		r := first(l)
		lib.Sink(r.Q)    // @sink(cell17)
		lib.Sink(r.Meta) // @sink(cell17)
	}
}
