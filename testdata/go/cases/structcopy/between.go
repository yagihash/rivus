package structcopy

import "example.com/cases/lib"

// A function that copies a struct of one argument into a field of another: the pointers inside the copy are those of the
// original, and a field of the copy of its own is not.

type cell struct{ v, w string }
type held struct {
	u *cell
	n string
}
type keeper struct{ in, other held }

func newKeeper() *keeper {
	return &keeper{in: held{u: &cell{}}, other: held{u: &cell{}}}
}

func copyIn(a, r *keeper) { a.in = r.in }

func copyValue(a *keeper, h held) { a.in = h }

func copyThrough(a, r *keeper) { copyIn(a, r) }

func (k *keeper) takeIn(r *keeper) { k.in = r.in }

func CopyBetween() {
	r, r2 := newKeeper(), newKeeper()
	a := &keeper{}
	copyIn(a, r)
	a.in.u.v = lib.Source() // @source(b1)
	lib.Sink(r.in.u.v)      // @sink(b1)
	lib.Sink(r2.in.u.v)
	lib.Sink(r.in.u.w)
	lib.Sink(r.other.u.v)
	a.in.n = lib.Source()
	lib.Sink(r.in.n)
}

func CopyValueBetween() {
	r := newKeeper()
	a := &keeper{}
	copyValue(a, r.in)
	a.in.u.v = lib.Source() // @source(b2)
	lib.Sink(r.in.u.v)      // @sink(b2)
	lib.Sink(r.other.u.v)
	a.in.n = lib.Source()
	lib.Sink(r.in.n)
}

func CopyBetweenTwoCalls() {
	r, r2 := newKeeper(), newKeeper()
	a := &keeper{}
	copyThrough(a, r)
	a.in.u.v = lib.Source() // @source(b3)
	lib.Sink(r.in.u.v)      // @sink(b3)
	lib.Sink(r2.in.u.v)
}

func CopyBetweenMethod() {
	r, r2 := newKeeper(), newKeeper()
	a := &keeper{}
	a.takeIn(r)
	a.in.u.v = lib.Source() // @source(b4)
	lib.Sink(r.in.u.v)      // @sink(b4)
	lib.Sink(r2.in.u.v)
}

func CopyBetweenSameFunction() {
	r, r2 := newKeeper(), newKeeper()
	a := &keeper{}
	a.in = r.in
	a.in.u.v = lib.Source() // @source(b5)
	lib.Sink(r.in.u.v)      // @sink(b5)
	lib.Sink(r2.in.u.v)
	a.in.n = lib.Source()
	lib.Sink(r.in.n)
}
