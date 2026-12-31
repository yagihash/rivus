// Package elemput: a function puts a pointer it was given into an element of a slice, or on a channel, that it was given, and
// the caller writes through what it takes out: the write is to the object that was given. A function whose name ends in F has
// that flow, and one that ends in C has none.
package elemput

import "example.com/cases/lib"

type O struct{ val string }

func putSlice(l []*O, o *O)   { l[0] = o }
func putNamed(l List, o *O)   { l[0] = o }
func (l *List) put(o *O)      { (*l)[0] = o }
func putChan(c chan *O, o *O) { c <- o }
func putBoxChan(b *box, o *O) { b.c <- o }
func putSelect(c chan<- *O, o *O) {
	select {
	case c <- o:
	default:
	}
}

type List []*O

type box struct{ c chan *O }

func SliceF() {
	o, l := &O{}, make([]*O, 1)
	putSlice(l, o)
	l[0].val = lib.Source()
	lib.Sink(o.val)
}

func SliceC() {
	o, p, l := &O{}, &O{}, make([]*O, 1)
	putSlice(l, o)
	l[0].val = lib.Source()
	lib.Sink(p.val)
}

func NamedF() {
	o, l := &O{}, make(List, 1)
	putNamed(l, o)
	l[0].val = lib.Source()
	lib.Sink(o.val)
}

func PointerF() {
	o, l := &O{}, make(List, 1)
	l.put(o)
	l[0].val = lib.Source()
	lib.Sink(o.val)
}

func ChanF() {
	o, c := &O{}, make(chan *O, 1)
	putChan(c, o)
	(<-c).val = lib.Source()
	lib.Sink(o.val)
}

func ChanC() {
	o, p, c := &O{}, &O{}, make(chan *O, 1)
	putChan(c, o)
	(<-c).val = lib.Source()
	lib.Sink(p.val)
}

func OtherChanC() {
	o, c, d := &O{}, make(chan *O, 1), make(chan *O, 1)
	putChan(c, o)
	d <- &O{}
	(<-d).val = lib.Source()
	lib.Sink(o.val)
}

func BoxChanF() {
	o, b := &O{}, &box{c: make(chan *O, 1)}
	putBoxChan(b, o)
	(<-b.c).val = lib.Source()
	lib.Sink(o.val)
}

func SelectF() {
	o, c := &O{}, make(chan *O, 1)
	putSelect(c, o)
	(<-c).val = lib.Source()
	lib.Sink(o.val)
}

func LocalSliceF() {
	o, l := &O{}, make([]*O, 1)
	l[0] = o
	l[0].val = lib.Source()
	lib.Sink(o.val)
}

func LocalSliceC() {
	o, p, l := &O{}, &O{}, make([]*O, 1)
	l[0] = o
	l[0].val = lib.Source()
	lib.Sink(p.val)
}

func LocalChanF() {
	o, c := &O{}, make(chan *O, 1)
	c <- o
	(<-c).val = lib.Source()
	lib.Sink(o.val)
}

func LocalChanC() {
	o, p, c := &O{}, &O{}, make(chan *O, 1)
	c <- o
	(<-c).val = lib.Source()
	lib.Sink(p.val)
}

type H struct{ kids []*O }

func putDeep(l []*H, o *O) { l[0].kids[0] = o }

// Only what a parameter's own elements hold is followed: one inside an element would be one for every element of l.
func DeepC() {
	o, a, b := &O{}, &H{kids: make([]*O, 1)}, &H{kids: []*O{{}}}
	l := []*H{a, b}
	putDeep(l, o)
	l[1].kids[0].val = lib.Source()
	lib.Sink(o.val)
}
