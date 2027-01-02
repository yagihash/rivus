// Package typedmodel: objects that a model gives elements or keys that their declared types do not have (rows.yaml), written
// and read where the type is told and where it is not (an interface, a generic struct, the value of a map, a channel). What
// is put under one of the two is found under the other.
package typedmodel

import "example.com/cases/lib"

type bag struct{ n int }

func (b *bag) Put(s string) { b.n++ }
func (b *bag) Get() string  { return "" }

type keyed struct{ n int }

func (b *keyed) Put(k, s string)     { b.n++ }
func (b *keyed) Get(k string) string { return "" }

type word string

func (w *word) Put(s string) { *w = "" }
func (w *word) Get() string  { return "" }

type box struct{ v any }

type generic[E any] struct {
	p     bag
	k     keyed
	v     E
	other string
}

func fill(s string) *box {
	p := &bag{}
	p.Put(s)
	return &box{p}
}

func read(p *bag) string            { return p.Get() }
func put(p *bag, s string)          { p.Put(s) }
func get(p *keyed, k string) string { return p.Get(k) }
func set(p *keyed, k, s string)     { p.Put(k, s) }

func keyOfTheCaller() {
	p := &keyed{}
	p.Put("a", lib.Source()) // @source(keyread)
	lib.Sink(get(p, "a"))    // @sink(keyread)
}

func keyThroughWrappers(k string) {
	p := &keyed{}
	set(p, k, lib.Source()) // @source(keyboth)
	lib.Sink(get(p, k))     // @sink(keyboth)
}

func typedThenAny() {
	b := fill(lib.Source())    // @source(any)
	lib.Sink(b.v.(*bag).Get()) // @sink(any)
}

func typedThenGeneric() {
	g := &generic[int]{}
	put(&g.p, lib.Source()) // @source(generic)
	lib.Sink(g.p.Get())     // @sink(generic)
	lib.Sink(g.other)       // @sink(none)
}

func genericThenTyped() {
	g := &generic[int]{}
	g.p.Put(lib.Source()) // @source(back)
	lib.Sink(read(&g.p))  // @sink(back)
}

func genericThenTypedKey() {
	g := &generic[int]{}
	g.k.Put("a", lib.Source()) // @source(backkey)
	lib.Sink(get(&g.k, "a"))   // @sink(backkey)
}

func mapThenTyped() {
	p := &keyed{}
	m := map[string]*keyed{"x": p}
	m["x"].Put("a", lib.Source()) // @source(map)
	lib.Sink(get(p, "a"))         // @sink(map)
}

func typedThenChannel() {
	p := &bag{}
	put(p, lib.Source()) // @source(chan)
	c := make(chan *bag, 1)
	c <- p
	lib.Sink((<-c).Get()) // @sink(chan)
}

func belowAString() {
	w := word("")
	var a any = &w
	a.(*word).Put(lib.Source()) // @source(word)
	lib.Sink(w.Get())           // @sink(word)
}
