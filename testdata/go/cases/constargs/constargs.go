// Package constargs: a callee that picks where a value goes by a tag that the call gives as a constant. The flow of a call
// reaches the sink of its own tag and no other; a tag that is not a constant takes every branch.
package constargs

import "example.com/cases/lib"

// Out is where the values go: the callee of a call through an interface.
type Out interface {
	Put(tag, s string)
}

type fx struct{}

func (fx) Put(tag, s string) {
	switch tag {
	case "a":
		lib.Sink(s) // @sink(m-a)
	case "b":
		lib.SinkAny(s) // @sink(m-b)
	}
}

// ThroughMethod: the value goes to the sink of tag "a" only.
func ThroughMethod() {
	var o Out = fx{}
	o.Put("a", lib.Source()) // @source(m-a)
	o.Put("b", "fixed")
}

// ThroughMethodOther: the same value, the other tag.
func ThroughMethodOther() {
	var o Out = fx{}
	o.Put("a", "fixed")
	o.Put("b", lib.Source()) // @source(m-b)
}

// put picks the sink with ifs.
func put(tag, s string) {
	if tag == "a" {
		lib.Sink(s) // @sink(p-a)
	}
	if tag == "b" {
		lib.SinkAny(s) // @sink(p-b)
	}
}

func Plain() {
	put("a", lib.Source()) // @source(p-a)
	put("b", "fixed")
}

// Both: two calls with two constants, each value to its own sink.
func Both() {
	put("a", lib.Source()) // @source(p-a)
	put("b", lib.Source()) // @source(p-b)
}

// putd is called with a tag that is not a constant.
func putd(tag, s string) {
	if tag == "a" {
		lib.Sink(s) // @sink(d)
	}
	if tag == "b" {
		lib.SinkAny(s) // @sink(d)
	}
}

func Dynamic(tag string) {
	s := lib.Source() // @source(d)
	putd(tag, s)
}

// Stats are two numbers that the handler gives to the output with a tag each.
type Stats struct{ Count, Total string }

type Adder struct {
	St  *Stats
	Out Out
}

func (a *Adder) Handle(extra string) {
	a.St.Total += extra
	a.Out.Put("a", a.St.Count)
	a.Out.Put("b", a.St.Total)
}

// Held: only the total is tainted, and it goes out with the tag "b".
func Held() {
	st := &Stats{Total: lib.Source()} // @source(m-b)
	a := &Adder{St: st, Out: fx{}}
	a.Handle("x")
}
