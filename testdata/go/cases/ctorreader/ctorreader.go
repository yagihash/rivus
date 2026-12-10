package ctorreader

import "example.com/cases/lib"

// A constructor that starts a reader of a cell of the object it builds (a goroutine that ranges over the object's channel); what
// the reader reads is put there later, by whoever got the object. The sink is in the reader, and the flow is the caller's.

type bus struct {
	ch   chan string
	done chan struct{}
}

func newBus() *bus {
	b := &bus{ch: make(chan string), done: make(chan struct{})}
	go b.run()
	return b
}

func (b *bus) run() {
	for s := range b.ch {
		lib.Sink(s) // the sink of the cell that a later caller fills
	}
	close(b.done)
}

func (b *bus) put(s string) { b.ch <- s }

// Fed puts a source into the channel of the bus that newBus made.
func Fed() {
	b := newBus()
	b.put(lib.Source()) // the source that fills the cell
	close(b.ch)
	<-b.done
}

// Idle never puts anything into the channel: the reader has nothing to read.
func Idle() {
	b := newBus()
	b.put("const")
	close(b.ch)
	<-b.done
}

// Own starts the reader in the function that fills the cell: the order does not matter in a function, and the flow is found
// without any help of the summary.
func Own() {
	b := &bus{ch: make(chan string), done: make(chan struct{})}
	go b.run()
	b.put(lib.Source())
	close(b.ch)
	<-b.done
}

type pair struct {
	out  chan string
	side chan string
}

func (p *pair) drain() {
	for s := range p.side {
		lib.Sink(s) // the sink of a cell of an object that is not the one that is returned
	}
}

// newPair returns out, and starts a reader of the channel of a second object that it keeps to itself: no caller can fill it, and
// the summary has no result for it to say.
func newPair() *pair {
	p := &pair{out: make(chan string), side: make(chan string)}
	q := &pair{side: make(chan string)}
	go q.drain()
	return p
}

func Pair() {
	_ = newPair()
}
