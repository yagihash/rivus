// Package chanrecvwrite: a write through an interface value that was received from a channel, used in place or kept in a
// variable, reaches what the value that was sent points to. Which value of the channel it is is not told.
package chanrecvwrite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"example.com/cases/lib"
)

type obj struct{ a, b string }

type putter interface{ put(string) }

type byPtr struct{ o *obj }

func (v *byPtr) put(s string) { v.o.a = s }

type byVal struct{ o *obj }

func (v byVal) put(s string) { v.o.a = s }

func inPlace() {
	o, other := &obj{}, &obj{}
	c := make(chan putter, 1)
	c <- &byPtr{o}
	(<-c).put(lib.Source()) // @source(inplace)
	lib.Sink(o.a)           // @sink(inplace)
	lib.Sink(o.b)           // @sink(none)
	lib.Sink(other.a)       // @sink(none)
}

func value() {
	o, other := &obj{}, &obj{}
	c := make(chan putter, 1)
	c <- byVal{o}
	(<-c).put(lib.Source()) // @source(value)
	lib.Sink(o.a)           // @sink(value)
	lib.Sink(other.a)       // @sink(none)
}

func variable() {
	o := &obj{}
	c := make(chan putter, 1)
	c <- &byPtr{o}
	p := <-c
	p.put(lib.Source()) // @source(variable)
	lib.Sink(o.a)       // @sink(variable)
}

func commaOK() {
	o := &obj{}
	c := make(chan putter, 1)
	c <- &byPtr{o}
	p, ok := <-c
	if ok {
		p.put(lib.Source()) // @source(commaok)
	}
	lib.Sink(o.a) // @sink(commaok)
}

func selected(done chan struct{}) {
	o := &obj{}
	c := make(chan putter, 1)
	c <- &byPtr{o}
	select {
	case p := <-c:
		p.put(lib.Source()) // @source(select)
	case <-done:
	}
	lib.Sink(o.a) // @sink(select)
}

func ranged() {
	o := &obj{}
	c := make(chan putter, 1)
	c <- &byPtr{o}
	close(c)
	for p := range c {
		p.put(lib.Source()) // @source(range)
	}
	lib.Sink(o.a) // @sink(range)
}

// Only the channel that was received from is written through.
func twoChannels() {
	o, other := &obj{}, &obj{}
	c, d := make(chan putter, 1), make(chan putter, 1)
	c <- &byPtr{o}
	d <- &byPtr{other}
	(<-c).put(lib.Source()) // @source(two)
	lib.Sink(o.a)           // @sink(two)
	lib.Sink(other.a)       // @sink(none)
}

func write(c chan putter, s string) { (<-c).put(s) }

func writeInCallee() {
	o, other := &obj{}, &obj{}
	c := make(chan putter, 1)
	c <- &byPtr{o}
	write(c, lib.Source()) // @source(callee)
	lib.Sink(o.a)          // @sink(callee)
	lib.Sink(other.a)      // @sink(none)
}

func writer() {
	var buf, other bytes.Buffer
	c := make(chan io.Writer, 1)
	c <- &buf
	fmt.Fprint(<-c, lib.Source()) // @source(writer)
	lib.Sink(buf.String())        // @sink(writer)
	lib.Sink(other.String())      // @sink(none)
}

func decoded() {
	type into struct{ A string }
	var v, w into
	c := make(chan any, 1)
	c <- &v
	_ = json.Unmarshal([]byte(lib.Source()), <-c) // @source(decoded)
	lib.Sink(v.A)                                 // @sink(decoded)
	lib.Sink(w.A)                                 // @sink(none)
}

func asserted() {
	o, other := &obj{}, &obj{}
	c := make(chan any, 1)
	c <- o
	(<-c).(*obj).a = lib.Source() // @source(asserted)
	lib.Sink(o.a)                 // @sink(asserted)
	lib.Sink(other.a)             // @sink(none)
}
