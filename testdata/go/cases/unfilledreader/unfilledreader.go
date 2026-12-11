package unfilledreader

import "example.com/cases/lib"

// A reader that is started on a cell of an object that the function made, where the object reaches somebody else than the
// function: what fills the cell is put there later, and the summary has no result to carry the sink back (only an object that
// is returned itself has one). Each form has a reader of its own, so that a note is told to its form by the place of its sink.

type holder struct {
	a *viaResult
	b *viaArg
}

type viaResult struct{ ch chan string }

func (b *viaResult) run() {
	for s := range b.ch {
		lib.Sink(s) // reader of the object kept in a field of the result
	}
}

// newHolder returns a holder that keeps the object: it is reached through a field of the result.
func newHolder() *holder {
	b := &viaResult{ch: make(chan string)}
	go b.run()
	return &holder{a: b}
}

type viaArg struct{ ch chan string }

func (b *viaArg) run() {
	for s := range b.ch {
		lib.Sink(s) // reader of the object put into an argument
	}
}

// fillHolder puts the object into the holder that the caller gave, and returns nothing.
func fillHolder(h *holder) {
	b := &viaArg{ch: make(chan string)}
	go b.run()
	h.b = b
}

type viaGlobal struct{ ch chan string }

func (b *viaGlobal) run() {
	for s := range b.ch {
		lib.Sink(s) // reader of the object put into a global
	}
}

var shared *viaGlobal

// publish puts the object into a global, and returns nothing.
func publish() {
	b := &viaGlobal{ch: make(chan string)}
	go b.run()
	shared = b
}

type kept struct{ ch chan string }

func (b *kept) run() {
	for s := range b.ch {
		lib.Sink(s) // reader of an object that nobody else reaches
	}
}

// keep starts a reader of an object that stays in the function.
func keep() {
	b := &kept{ch: make(chan string)}
	go b.run()
}
