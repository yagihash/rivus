package taint

import (
	"slices"
	"strings"
	"testing"
)

// The result of a method that has a row with value_from does not take the labels that made the receiver a source as a
// whole; arguments, results the row does not point at, and what the program writes into the receiver are followed as
// before.
func TestOwnResultsDoNotTakeTheReceiverLabels(t *testing.T) {
	const src = `package zz

type Req struct {
	v, w string
	next *Req
}

type Getter interface{ Get() string }

// no implementation: the calls are not read
type Ext interface {
	NoBody(s string) string
	Same(o Ext) string
	Mov(o Ext) string
}

func Ext2() Ext { return nil }

func NewReq() *Req { return nil }

type Outer struct{ *Req }

type Source interface{ Read() string }

func Open() Source { return nil }

func In() string { return "" }

func Out(s string) {}

var sink string

// bodies that are read
func (r *Req) None() string          { return r.v }
func (r *Req) Other() string         { return r.v }
func (r Req) Value() string          { return r.v }
func (r *Req) Self() *Req            { return r }
func (r *Req) Add(s string) string   { return r.v + s }
func (r *Req) Two() (string, string) { return r.v, r.w }
func (r *Req) First() (string, string) {
	return r.v, r.w
}
func (r *Req) Kept() string    { return r.v }
func (r *Req) Moved() string   { return r.v }
func (r *Req) Get() string     { return r.v }
func (r *Req) Sinks() string   { Out(r.v); return "" }
func (r *Req) Deep() *Req      { return r.next }
func (r *Req) Split() (string, string) { return "", "" }
func (r *Req) Written() string { return r.v }
func (r *Req) Param() string   { return r.v }
func (r *Req) Two2() (string, string) { return r.v, r.w }

// dropped

func none(r *Req) { Out(r.None()) }

func value(r Req) { Out(r.Value()) }

func self(r *Req) { Out(r.Self().v) }

// a source that is typed as an interface, and a row of the method of the interface
func iface() { Out(Open().Read()) }

func both(r *Req) {
	a, b := r.Two2()
	Out(a)
	Out(b)
}

func ret(r *Req) string { return r.None() }

func viaReturn(r *Req) { Out(ret(r)) }

func wrap(r *Req) string { return ret(r) }

func viaTwoReturns(r *Req) { Out(wrap(r)) }

func put(r *Req) { Out(r.None()) }

func passed(r *Req) { put(r) }

func methodValue(r *Req) {
	f := r.None
	Out(f())
}

func boxed(r *Req) {
	var g Getter = r
	Out(g.Get())
}

func first(r *Req) {
	a, _ := r.First()
	Out(a)
}

func noBody() { Out(Ext2().NoBody("")) }

// an argument that is the receiver's own value is an argument
func sameArg() {
	e := Ext2()
	Out(e.Same(e))
}

func otherArg() { Out(Ext2().Same(Ext2())) }

func sameMoved() {
	e := Ext2()
	Out(e.Mov(e))
}

func otherMoved() { Out(Ext2().Mov(Ext2())) }

// what moves the receiver alone takes nothing of it
func movedNoArg() { Out(Ext2().Mov(nil)) }

func moved(r *Req) { Out(r.Moved()) }

// the label of the row alone
func other(r *Req) { Out(r.Other()) }

// kept

func field(r *Req) { Out(r.v) }

func arg(r *Req) { Out(r.Add(In())) }

func noBodyArg() { Out(Ext2().NoBody(In())) }

// another source that the program puts into the receiver
func (r *Req) NextV() string { return r.next.v }

func writtenInside(r *Req) {
	r.next = NewReq()
	Out(r.NextV())
}

func ownArg(r *Req) { Out(r.Add(r.w)) }

func second(r *Req) {
	_, b := r.First()
	Out(b)
}

func written(r *Req) {
	r.v = In()
	Out(r.None())
}

func writtenReturn(r *Req) { r.v = In(); Out(ret(r)) }

func keptRow(r *Req) { Out(r.Kept()) }

// a flow to every result beside a row that points at the first
func splitFirst(r *Req) {
	a, _ := r.Split()
	Out(a)
}

func splitSecond(r *Req) {
	_, b := r.Split()
	Out(b)
}

func inClosure(r *Req) { func() { Out(r.None()) }() }

func apply(f func() string) string { return f() }

func valuePassed(r *Req) { Out(apply(r.None)) }

func intoStruct(r *Req) {
	h := struct{ s string }{r.None()}
	Out(h.s)
}

type Box[T any] struct{ v T }

func (b *Box[T]) Get() T { return b.v }

func generic(b *Box[string]) { Out(b.Get()) }

func (b *Box[T]) Raw() T { return b.v }

func genericKept(b *Box[string]) { Out(b.Raw()) }

// the argument is the receiver's own value: what comes from an argument is followed as before
func (r *Req) Echo(o *Req) string { return o.v }

func selfArg(r *Req) { Out(r.Echo(r)) }

// a row that says nothing of the results
func writesOnly(r *Req) { Out(r.Written()) }

func paramOnly(r *Req) { Out(r.Param()) }

// a pointer into the receiver is the receiver's own memory, and a method of an embedded value is called on a field: both
// are read as before
func deep(r *Req) { Out(r.Deep().v) }

func promoted(o *Outer) { Out(o.None()) }

func insideSinks(r *Req) { r.Sinks() }
`
	const file = `model: a/b
language: go
entries:
- function: zz.In
  value_from: [{label: http.request, at: result0}]
- type: "*zz.Req"
  value_from: [{label: http.request, as: parameter}]
- type: zz.Req
  value_from: [{label: http.request, as: parameter}]
- function: zz.Ext2
  value_from: [{label: http.request, at: result0}]
- function: zz.NewReq
  value_from: [{label: http.request, at: result0}]
- function: (*zz.Req).Echo
  value_from: none
- type: "*zz.Box[string]"
  value_from: [{label: http.request, as: parameter}]
- function: (*zz.Box[T]).Get
  value_from: none
- function: (*zz.Req).NextV
  value_from: none
- function: (*zz.Req).None
  value_from: none
- function: (*zz.Req).Self
  value_from: none
- function: (*zz.Req).Deep
  value_from: none
- function: (zz.Req).Value
  value_from: none
- function: (*zz.Req).Add
  value_from: none
- function: (*zz.Req).Sinks
  value_from: none
- function: (*zz.Req).Get
  value_from: none
- function: (*zz.Req).First
  value_from: [{label: file.content, at: result0}]
- function: (*zz.Req).Other
  value_from: [{label: file.content, at: result}]
- function: (*zz.Req).Moved
  value_from: none
  moves: [{from: recv, to: result}]
- function: (*zz.Req).Kept
  moves: [{from: recv, to: result}]
- function: zz.Open
  value_from: [{label: http.request, at: result0}]
- type: "*zz.Outer"
  value_from: [{label: http.request, as: parameter}]
- function: (zz.Source).Read
  value_from: none
- function: (*zz.Req).Two2
  value_from: none
- function: (*zz.Req).Split
  value_from: [{label: file.content, at: result0}]
  moves: [{from: recv, to: result}]
- function: (*zz.Req).Written
  value_from: [{label: file.content, at: arg0}]
- function: (*zz.Req).Param
  value_from: [{label: file.content, at: recv, as: parameter}]
- function: (zz.Ext).NoBody
  value_from: none
- function: (zz.Ext).Same
  value_from: none
- function: (zz.Ext).Mov
  value_from: none
  moves: [{from: arg0, to: result}]
`
	res := wholeSourceResult(t, map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": src}, file)
	got := map[string][]string{}
	for _, f := range res.Findings {
		name := enclosingName(src, f.Sink.Position.Line)
		got[name] = append(got[name], f.Labels...)
	}
	for name, l := range got {
		slices.Sort(l)
		got[name] = slices.Compact(l)
	}
	want := map[string]string{
		"first": "file_content", "other": "file_content",
		"field": "user_input", "arg": "user_input", "sameArg": "user_input", "otherArg": "user_input",
		"sameMoved": "user_input", "otherMoved": "user_input", "noBodyArg": "user_input", "ownArg": "user_input",
		// the row points at result0 alone; a call source of the engine gives its label to every result
		"second":  "file_content user_input",
		"written": "user_input", "writtenReturn": "user_input", "keptRow": "user_input", "Sinks": "user_input",
		"splitFirst": "file_content", "splitSecond": "file_content user_input",
		"writtenInside": "user_input", "genericKept": "user_input", "selfArg": "user_input",
		"writesOnly": "user_input", "deep": "user_input", "promoted": "user_input",
		// the row speaks of the receiver only: the result has what the receiver holds, and what the method itself receives
		"paramOnly": "file_content user_input",
	}
	for name, l := range got {
		if strings.Join(l, " ") != want[name] {
			t.Errorf("%s: labels %q, want %q", name, l, want[name])
		}
	}
	for name := range want {
		if got[name] == nil {
			t.Errorf("%s: no finding, want %q", name, want[name])
		}
	}
}
