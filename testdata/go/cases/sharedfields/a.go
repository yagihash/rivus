// Package sharedfields: a result holds one object in two of its fields, so what is written through one is read through the other.
package sharedfields

import "example.com/cases/lib"

type Tx struct{ log string }

type Repo struct{ tx *Tx }

type World struct {
	tx     *Tx
	users  *Repo
	orders *Repo
}

func newTx() *Tx { return &Tx{} }

func newRepo(tx *Tx) *Repo { return &Repo{tx: tx} }

type Pair struct{ a, b *Tx }

func pair() *Pair {
	t := &Tx{}
	return &Pair{a: t, b: t}
}

func apart() *Pair {
	return &Pair{a: &Tx{}, b: &Tx{}}
}

func open() *World {
	w := &World{tx: newTx()}
	w.users = newRepo(w.tx)
	w.orders = newRepo(w.tx)
	return w
}

func openApart() *World {
	w := &World{tx: newTx()}
	w.users = newRepo(newTx())
	return w
}

func Literal() {
	w := pair()
	w.a.log = lib.Source() // @source(lit)
	lib.Sink(w.b.log)      // @sink(lit)
}

func LiteralBack() {
	w := pair()
	w.b.log = lib.Source() // @source(back)
	lib.Sink(w.a.log)      // @sink(back)
}

func LiteralApart() {
	w := apart()
	w.a.log = lib.Source()
	lib.Sink(w.b.log)
}

func Built() {
	w := open()
	w.users.tx.log = lib.Source() // @source(built)
	lib.Sink(w.tx.log)            // @sink(built)
}

func BuiltBoth() {
	w := open()
	w.users.tx.log = lib.Source() // @source(both)
	lib.Sink(w.orders.tx.log)     // @sink(both)
}

func BuiltApart() {
	w := openApart()
	w.users.tx.log = lib.Source()
	lib.Sink(w.tx.log)
}

// Two calls make two objects.
func TwoCalls() {
	w := open()
	v := open()
	w.users.tx.log = lib.Source()
	lib.Sink(v.tx.log)
}

type Set struct {
	one *Tx
	all []*Tx
}

func newSet() *Set {
	t := &Tx{}
	return &Set{one: t, all: []*Tx{&Tx{}, t}}
}

// Which element holds the object is not told, so another element is not taken for it.
func OtherElement() {
	s := newSet()
	s.all[0].log = lib.Source()
	lib.Sink(s.one.log)
}
