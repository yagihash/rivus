package structbuilder

import "example.com/cases/lib"

// A setter that takes a struct and returns its receiver: the result is the receiver itself, not an object that rivus only takes
// to be it through a pointer, so a flow through it has no pointer_alias note.

type cell struct{ v string }
type held struct{ u *cell }
type keeper struct {
	in   held
	name string
}

func (k *keeper) with(h held) *keeper { k.in = h; return k }

func (k *keeper) setName(n string) { k.name = n }

func Builder() {
	k := &keeper{}
	k.with(held{u: &cell{}}).name = lib.Source() // @source(a1)
	lib.Sink(k.name)                             // @sink(a1)
}

func BuilderCall() {
	k := &keeper{}
	k.with(held{u: &cell{}}).setName(lib.Source()) // @source(a2)
	lib.Sink(k.name)                               // @sink(a2)
}
