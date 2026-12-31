package sharedfields

import "example.com/cases/lib"

// An object that a result holds both in a field and as an element of a list or a map.

type Set struct {
	one *Tx
	all []*Tx
}

func newSet() *Set {
	t := &Tx{}
	return &Set{one: t, all: []*Tx{&Tx{}, t}}
}

func appended() *Set {
	t := &Tx{}
	s := &Set{one: t}
	s.all = append(s.all, t)
	return s
}

func setApart() *Set {
	return &Set{one: &Tx{}, all: []*Tx{&Tx{}}}
}

func wrapSet() *Set { return newSet() }

type Index struct {
	one  *Tx
	byID map[string]*Tx
}

func newIndex() *Index {
	t := &Tx{}
	return &Index{one: t, byID: map[string]*Tx{"t": t}}
}

func ListToField() {
	s := newSet()
	s.all[1].log = lib.Source() // @source(listw)
	lib.Sink(s.one.log)         // @sink(listw)
}

func FieldToList() {
	s := newSet()
	s.one.log = lib.Source() // @source(listr)
	lib.Sink(s.all[1].log)   // @sink(listr)
}

func ListWrapped() {
	s := wrapSet()
	s.all[1].log = lib.Source() // @source(listwrap)
	lib.Sink(s.one.log)         // @sink(listwrap)
}

func ListAppended() {
	s := appended()
	s.all[0].log = lib.Source() // @source(listapp)
	lib.Sink(s.one.log)         // @sink(listapp)
}

func MapToField() {
	x := newIndex()
	x.byID["t"].log = lib.Source() // @source(mapw)
	lib.Sink(x.one.log)            // @sink(mapw)
}

// Which element holds the object is not told, so a write to another element is found too, with a note: it does not happen.
func OtherElement() {
	s := newSet()
	s.all[0].log = lib.Source() // @source(otherelem)
	lib.Sink(s.one.log)         // @sink(otherelem)
}

func ListApart() {
	s := setApart()
	s.all[0].log = lib.Source()
	lib.Sink(s.one.log)
}

func ListTwoCalls() {
	s := newSet()
	v := newSet()
	s.all[1].log = lib.Source()
	lib.Sink(v.one.log)
}
