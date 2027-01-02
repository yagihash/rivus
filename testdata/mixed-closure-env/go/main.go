// Command main is read alone and with the Rust crate beside it (TestARustClosureDoesNotChangeGoAndDart): the findings and
// the notes are the same. Each function is a shape that a program with closure environments is followed differently for.
package main

import (
	"os"
	"os/exec"
)

type O struct{ v string }

func (o *O) Set(s string) { o.v = s }

type S struct{ p *string }

type Setter interface{ Set(string) }

func src() string   { return os.Getenv("X") }
func sink(s string) { exec.Command(s).Run() }

func wrap(o *O) Setter { return o }

func setter(o *O) func(string) { return func(s string) { o.v = s } }

func apply(f func(string), s string) { f(s) }

func appended() {
	o := &O{}
	l := append([]*O{}, o)
	l[0].v = src()
	sink(o.v)
}

func indexed() {
	o := &O{}
	l := []*O{nil}
	l[0] = o
	l[0].v = src()
	sink(o.v)
}

func sent() {
	o := &O{}
	c := make(chan *O, 1)
	c <- o
	(<-c).v = src()
	sink(o.v)
}

func asInterface() {
	o := &O{}
	wrap(o).Set(src())
	sink(o.v)
}

func closureSetter() {
	o := &O{}
	f := setter(o)
	f(src())
	sink(o.v)
}

func mapCopy() {
	x := ""
	a := S{p: &x}
	m := map[string]S{"k": a}
	b := m["k"]
	*b.p = src()
	sink(x)
}

func applied() {
	o := &O{}
	apply(func(s string) { o.v = s }, src())
	sink(o.v)
}

type B struct{ v string }

func reset(b *B) { b.v = "k" }

func (b *B) Clear() *B { b.v = "k"; return b }

func overwritten() {
	b := &B{}
	b.v = src()
	reset(b)
	sink(b.v)
}

func chained() {
	b := &B{}
	b.v = src()
	c := b.Clear()
	sink(c.v)
}

func ordered() {
	c := make(chan string, 2)
	c <- "k"
	x := <-c
	c <- src()
	sink(x)
}

func main() {
	appended()
	indexed()
	sent()
	asInterface()
	closureSetter()
	mapCopy()
	applied()
	overwritten()
	chained()
	ordered()
	option()
	partly()
	into()
	setterOfDep()
	dropped()
}
