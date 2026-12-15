// Package paramstrong: a store through what a parameter points to, followed in the same block by a read of the same place, reads what
// the store wrote and nothing of what the caller held there (internal/taint/strongparam.go). Where a call or another store is
// between, the store is on one branch only, or the place is another one, the caller's value may still be read.
package paramstrong

import "example.com/cases/lib"

type Stats struct{ Last, Other string }

type Noter struct{ St *Stats }

func record(s string) { _ = s }

// the store is read at once: the incoming Last is gone
func (n *Noter) Handle(msg string) {
	n.St.Last = msg
	lib.Sink(n.St.Last)
}

func Overwritten() {
	st := &Stats{Last: lib.Source()}
	(&Noter{St: st}).Handle("k") // no flow: Last is "k" where it is read
}

// the message itself reaches the sink
func (n *Noter) HandleMsg(msg string) {
	n.St.Last = msg
	lib.Sink(n.St.Last) // @sink(msg)
}

func MessageFlows() {
	st := &Stats{}
	(&Noter{St: st}).HandleMsg(lib.Source()) // @source(msg)
}

// another field of the same object is not overwritten
func (n *Noter) HandleOther(msg string) {
	n.St.Last = msg
	lib.Sink(n.St.Other) // @sink(other)
}

func OtherFieldFlows() {
	st := &Stats{Other: lib.Source()} // @source(other)
	(&Noter{St: st}).HandleOther("k")
}

// a call between: it may write the object through another pointer
func (n *Noter) HandleCall(msg string) {
	n.St.Last = msg
	record(msg)
	lib.Sink(n.St.Last) // @sink(call)
}

func CallBetween() {
	st := &Stats{Last: lib.Source()} // @source(call)
	(&Noter{St: st}).HandleCall("k")
}

// the store is on one branch only
func (n *Noter) HandleBranch(msg string, c bool) {
	if c {
		n.St.Last = msg
	}
	lib.Sink(n.St.Last) // @sink(branch)
}

func BranchOnly(c bool) {
	st := &Stats{Last: lib.Source()} // @source(branch)
	(&Noter{St: st}).HandleBranch("k", c)
}

// a store through another pointer to the same object is between
func (n *Noter) HandleAlias(m *Stats, msg string) {
	n.St.Last = msg
	m.Last = lib.Source() // @source(alias)
	lib.Sink(n.St.Last)   // @sink(alias)
}

func AliasBetween() {
	st := &Stats{}
	(&Noter{St: st}).HandleAlias(st, "k")
}
