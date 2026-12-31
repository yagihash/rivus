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

// changed is a copy of x with another kind.
func changed(x reflect.Value) reflect.Value {
	n := reflect.New(x.Type()).Elem()
	n.Set(x)
	n.Field(0).SetInt(2)
	return n
}

// resend takes the element out of the channel and sends a changed copy of it.
func resend(ch reflect.Value) {
	x, _ := ch.Recv()
	ch.Send(changed(x))
}

type chanFrame struct {
	Kind int
	T    string
}

type chanConn struct{ C chan chanFrame }

func bumpChan(v any) { resend(reflect.ValueOf(v).Elem().Field(0)) }

func ChanF() {
	c := &chanConn{C: make(chan chanFrame, 1)}
	c.C <- chanFrame{Kind: 1, T: lib.Source()}
	bumpChan(c)
	f := <-c.C
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type bareFrame struct {
	Kind int
	T    string
}

func bumpBare(v any) { resend(reflect.ValueOf(v)) }

func BareChanF() {
	c := make(chan bareFrame, 1)
	c <- bareFrame{Kind: 1, T: lib.Source()}
	bumpBare(c)
	f := <-c
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type mapFrame struct {
	Kind int
	T    string
}

type mapConn struct{ M map[int]mapFrame }

func bumpMap(v any) {
	m := reflect.ValueOf(v).Elem().Field(0)
	k := reflect.ValueOf(0)
	m.SetMapIndex(k, changed(m.MapIndex(k)))
}

func MapF() {
	c := &mapConn{M: map[int]mapFrame{0: {Kind: 1, T: lib.Source()}}}
	bumpMap(c)
	f := c.M[0]
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type funcFrame struct {
	Kind int
	T    string
}

type funcConn struct {
	Get func() funcFrame
	Put func(funcFrame)
}

// a changed copy of what one function returns is given to the other
func bumpFunc(v any) {
	r := reflect.ValueOf(v).Elem()
	r.Field(1).Call([]reflect.Value{changed(r.Field(0).Call(nil)[0])})
}

func FuncF() {
	ch := make(chan funcFrame, 1)
	ch <- funcFrame{Kind: 1, T: lib.Source()}
	c := &funcConn{Get: func() funcFrame { return <-ch }, Put: func(f funcFrame) { ch <- f }}
	bumpFunc(c)
	f := <-ch
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type madeFrame struct {
	Kind int
	T    string
}

type madeConn struct{ Get func() madeFrame }

// the function is replaced by one that returns a changed copy
func replaceFunc(v any) {
	get := reflect.ValueOf(v).Elem().Field(0)
	old := reflect.ValueOf(get.Interface())
	get.Set(reflect.MakeFunc(get.Type(), func([]reflect.Value) []reflect.Value {
		return []reflect.Value{changed(old.Call(nil)[0])}
	}))
}

func MadeFuncF() {
	v := madeFrame{Kind: 1, T: lib.Source()}
	c := &madeConn{Get: func() madeFrame { return v }}
	replaceFunc(c)
	f := c.Get()
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type putFrame struct {
	Kind int
	T    string
}

var puts = make(chan putFrame, 1)

func put(f putFrame) { puts <- f }

// a function that reflection holds is given a changed copy
func bumpPut(fn any) {
	x, _ := reflect.ValueOf(puts).Recv()
	reflect.ValueOf(fn).Call([]reflect.Value{changed(x)})
}

func PutF() {
	puts <- putFrame{Kind: 1, T: lib.Source()}
	bumpPut(put)
	f := <-puts
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type maybeFrame struct {
	Kind int
	T    string
}

var flip = true

// a changed copy is returned: nothing is set
func maybe(v any) any {
	if flip {
		return changed(reflect.ValueOf(v)).Interface()
	}
	return v
}

func MaybeF() {
	f := maybe(maybeFrame{Kind: 1, T: lib.Source()}).(maybeFrame)
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type methodFrame struct {
	Kind int
	T    string
}

func (f methodFrame) Emit() {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// a method is called on a changed copy
func MethodF() {
	f := methodFrame{Kind: 1, T: lib.Source()}
	f.Emit()
	changed(reflect.ValueOf(f)).Method(0).Call(nil)
}

// a changed copy of what an interface holds is put into it
func replace(slot reflect.Value) { slot.Set(changed(slot.Elem())) }

type fieldFrame struct {
	Kind int
	T    string
}

type fieldConn struct{ A any }

func AnyFieldF() {
	c := &fieldConn{A: fieldFrame{Kind: 1, T: lib.Source()}}
	replace(reflect.ValueOf(c).Elem().Field(0))
	f := c.A.(fieldFrame)
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type pointerFrame struct {
	Kind int
	T    string
}

func AnyPointerF() {
	c := any(pointerFrame{Kind: 1, T: lib.Source()})
	replace(reflect.ValueOf(&c).Elem())
	f := c.(pointerFrame)
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

func GivenKinds(f readFrame, g ownFrame, h printFrame, i jsonConnFrame, j sliceFrame, k embeddedFrame, l givenFrame, m chanFrame, n bareFrame, o mapFrame, p funcFrame, q madeFrame, r putFrame, t maybeFrame, u methodFrame, v fieldFrame, w pointerFrame) int {
	switch {
	case f.Kind == 1, g.Kind == 1, h.Kind == 1, i.Kind == 1, j.Kind == 1, k.Kind == 1, l.Kind == 1, m.Kind == 1, n.Kind == 1, o.Kind == 1, p.Kind == 1, q.Kind == 1, r.Kind == 1, t.Kind == 1, u.Kind == 1, v.Kind == 1, w.Kind == 1:
		return 1
	}
	return 0
}
