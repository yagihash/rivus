// Package recvuse has the shapes of a use at the receiver (used_as at: recv of rules.yaml). Each function has its own
// source, so a finding says by the function of its source which shape it is of.
package recvuse

import "net/http"

func source() string { return "" }

// V has its receiver as a use of Run.
type V struct{ q, other string }

func (V) Run(string) {}

// P is V with a pointer receiver.
type P struct{ q string }

func (*P) Run(string) {}

// I is called through the interface.
type I interface{ Do(string) }

// T implements I.
type T struct{ q string }

func (T) Do(string) {}

// Outer has Run by embedding.
type Outer struct{ V }

// M is implemented by N; the row of M.Go has match: implementations.
type M interface{ Go(string) }

// N implements M.
type N struct{ q string }

func (N) Go(string) {}

// W has the uses with conditions, with arguments beside the receiver and at a field of it.
type W struct{ q, other string }

func (W) Unless(string) {}
func (W) Only(any)      {}
func (W) Both(string)   {}
func (W) All(string)    {}
func (W) Field(string)  {}

// Plain has no receiver.
func Plain(string) {}

func value() { V{q: source()}.Run("c") }

func pointer() {
	p := &P{q: source()}
	p.Run("c")
}

func iface() {
	var i I = T{q: source()}
	i.Do("c")
}

func embedded() { Outer{V{q: source()}}.Run("c") }

func argOnly() { V{q: "c"}.Run(source()) }

// otherField taints a field beside q: the whole receiver is read, as a whole argument is.
func otherField() {
	v := V{q: "c", other: source()}
	v.Run("c")
}

// Whole has its argument, whole, as a use: what otherField's receiver answers.
func Whole(W) {}

func otherFieldOfArg() { Whole(W{q: "c", other: source()}) }

func implementation() { N{q: source()}.Go("c") }

func unlessSafe()  { W{q: source()}.Unless("safe") }
func unlessOther() { W{q: source()}.Unless("other") }
func onlyString()  { W{q: source()}.Only("s") }
func onlyInt()     { W{q: source()}.Only(1) }

func bothRecv()  { W{q: source()}.Both("c") }
func bothArg()   { W{q: "c"}.Both(source()) }
func allRecv()   { W{q: source()}.All("c") }
func allArg()    { W{q: "c"}.All(source()) }
func fieldUsed() { W{q: source()}.Field("c") }
func fieldElse() { W{q: "c", other: source()}.Field("c") }

func plain() { Plain(source()) }

// extended reaches a row of the built-in files to which rules.yaml adds the receiver.
func extended(req *http.Request) {
	c := &http.Client{Transport: transport(source())}
	_, _ = c.Do(req)
}

type rt struct{ host string }

func (rt) RoundTrip(*http.Request) (*http.Response, error) { return nil, nil }

func transport(host string) http.RoundTripper { return rt{host} }
