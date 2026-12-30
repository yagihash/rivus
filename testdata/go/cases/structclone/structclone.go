package structclone

import "example.com/cases/lib"

// A method that hands back a copy of the struct of its receiver.

type obj struct{ v string }
type record struct {
	first *obj
	name  string
}

func (r *record) clone() *record {
	a := new(record)
	*a = *r
	return a
}

func Written() {
	q := &record{first: &obj{}}
	a := q.clone() // @sink(note)
	a.first.v = lib.Source()
	lib.Sink(q.first.v)
}

func OwnField() {
	q := &record{first: &obj{}}
	a := q.clone()
	a.name = lib.Source()
	lib.Sink(q.name)
}
