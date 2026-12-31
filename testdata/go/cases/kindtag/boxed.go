package main

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"

	"example.com/cases/lib"
)

// A connection that holds its frames in an unexported field may be held by an interface: reflection cannot set what is
// behind that field.

type readFrame struct {
	Kind int
	T    string
}

type readConn struct{ in []readFrame }

func (c *readConn) Read(p []byte) (int, error) { return 0, nil }

func (c *readConn) push(f readFrame) { c.in = append(c.in, f) }

func drain(r io.Reader) { _, _ = r.Read(nil) }

func ReaderC() {
	c := &readConn{}
	drain(c)
	c.push(readFrame{Kind: 1, T: lib.Source()})
	c.push(readFrame{Kind: 2, T: "x"})
	f := c.in[0]
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type ownFrame struct {
	Kind int
	T    string
}

type ownConn struct{ in chan ownFrame }

func (c *ownConn) Close() {}

type closer interface{ Close() }

func OwnInterfaceC() {
	c := &ownConn{in: make(chan ownFrame, 2)}
	var cl closer = c
	c.in <- ownFrame{Kind: 1, T: lib.Source()}
	c.in <- ownFrame{Kind: 2, T: "x"}
	f := <-c.in
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
	cl.Close()
}

type printFrame struct {
	Kind int
	T    string
}

type printConn struct{ in chan printFrame }

func PrintlnC() {
	c := &printConn{in: make(chan printFrame, 2)}
	c.in <- printFrame{Kind: 1, T: lib.Source()}
	c.in <- printFrame{Kind: 2, T: "x"}
	fmt.Println(c)
	f := <-c.in
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type jsonConnFrame struct {
	Kind int
	T    string
}

type jsonConn struct{ Last jsonConnFrame }

// the kind changes through an exported field of what is decoded into
func JSONConnF(b []byte) {
	c := &jsonConn{Last: jsonConnFrame{Kind: 1, T: lib.Source()}}
	_ = json.Unmarshal(b, c)
	ch := make(chan jsonConnFrame, 1)
	ch <- c.Last
	f := <-ch
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type sliceFrame struct {
	Kind int
	T    string
}

type sliceConn struct{ In []sliceFrame }

func (c *sliceConn) push(f sliceFrame) { c.In = append(c.In, f) }

// an element of an exported slice can be set, though the connection is passed by value
func SliceF() {
	var c sliceConn
	c.push(sliceFrame{Kind: 1, T: lib.Source()})
	reflect.ValueOf(c).Field(0).Index(0).Field(0).SetInt(2)
	ch := make(chan sliceFrame, 1)
	ch <- c.In[0]
	f := <-ch
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type embeddedFrame struct {
	Kind int
	T    string
}

type embeddedPart struct{ Last embeddedFrame }

type embeddedConn struct{ embeddedPart }

// an unexported embedded struct gives its exported fields
func EmbeddedConnF() {
	c := &embeddedConn{embeddedPart{Last: embeddedFrame{Kind: 1, T: lib.Source()}}}
	reflect.ValueOf(c).Elem().Field(0).Field(0).Field(0).SetInt(2)
	ch := make(chan embeddedFrame, 1)
	ch <- c.Last
	f := <-ch
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type givenFrame struct {
	Kind int
	T    string
}

type givenConn struct{ in []givenFrame }

func (c *givenConn) push(f givenFrame) { c.in = append(c.in, f) }

// an exported method gives reflection the frames behind the unexported field
func (c *givenConn) Frames() []givenFrame { return c.in }

func GivenF() {
	c := &givenConn{}
	c.push(givenFrame{Kind: 1, T: lib.Source()})
	reflect.ValueOf(c).Method(0).Call(nil)[0].Index(0).Field(0).SetInt(2)
	f := c.in[0]
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

func GivenKinds(f readFrame, g ownFrame, h printFrame, i jsonConnFrame, j sliceFrame, k embeddedFrame, l givenFrame) int {
	switch {
	case f.Kind == 1, g.Kind == 1, h.Kind == 1, i.Kind == 1, j.Kind == 1, k.Kind == 1, l.Kind == 1:
		return 1
	}
	return 0
}
