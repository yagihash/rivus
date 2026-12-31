// Package chanrecvcall: a call of a function value or of an interface value that is received from a channel, by a
// range over it or with ok, has the callees that the one of a plain receive has.
package chanrecvcall

import "example.com/cases/lib"

type job interface{ run() string }

type cmdJob struct{ s string }

func (j *cmdJob) run() string { return j.s }

func RangeFunc() {
	s := lib.Source() // @source(rangefunc)
	c := make(chan func() string, 1)
	c <- func() string { return s }
	close(c)
	for f := range c {
		lib.Sink(f()) // @sink(rangefunc)
	}
}

type named func() string

func OKFunc() {
	s := lib.Source() // @source(okfunc)
	c := make(chan named, 1)
	c <- func() string { return s }
	if f, ok := <-c; ok {
		lib.Sink(f()) // @sink(okfunc)
	}
}

func RangeIface() {
	s := lib.Source() // @source(rangeiface)
	c := make(chan job, 1)
	c <- &cmdJob{s}
	close(c)
	for j := range c {
		lib.Sink(j.run()) // @sink(rangeiface)
	}
}

type (
	loud  func() string
	quiet func() string
)

type quietJob interface {
	job
	hush()
}

type clean struct{}

func (clean) run() string { return "" }
func (clean) hush()       {}

// What is sent on a channel of another type is not what is received.
func OtherChannel() {
	s := lib.Source() // @source(none)
	sent := make(chan loud, 1)
	sent <- func() string { return s }
	c := make(chan quiet, 1)
	c <- func() string { return "" }
	close(c)
	for f := range c {
		lib.Sink(f()) // @sink(none)
	}
	d := make(chan quietJob, 1)
	d <- clean{}
	if j, ok := <-d; ok {
		lib.Sink(j.run()) // @sink(none)
	}
}

// A channel that the function makes and keeps to itself holds what the function sends on it, however it is received:
// the closure that another function sends on its own channel of the same type is not called.
type own func() string

func OwnDirty() {
	c := make(chan own, 1)
	c <- func() string { return lib.Source() } // @source(own)
	close(c)
	for f := range c {
		lib.Sink(f()) // @sink(own)
	}
}

func OwnRange() {
	c := make(chan own, 1)
	c <- func() string { return "" }
	close(c)
	for f := range c {
		lib.Sink(f()) // @sink(none)
	}
}

func OwnOK() {
	c := make(chan own, 1)
	c <- func() string { return "" }
	if f, ok := <-c; ok {
		lib.Sink(f()) // @sink(none)
	}
}

func OwnSelect() {
	c := make(chan own, 1)
	c <- func() string { return "" }
	select {
	case f := <-c:
		lib.Sink(f()) // @sink(none)
	default:
	}
}
