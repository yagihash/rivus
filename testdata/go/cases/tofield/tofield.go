// Package tofield holds calls of functions whose model moves a value into a field of a result, of an argument or of the
// receiver (`to: result0.URL`). The bodies give nothing back: what moves is what the model says. A function named want...
// has a finding, and one named no... has none.
package tofield

type Leaf struct{ G, H string }

type Res struct {
	F, G string
	In   Leaf
	P    *Leaf
	S    *string
	M    []string
}

type Client struct{ Addr, Name string }

type Box struct{ R Res }

func Get() string    { return "" }
func Out(s string)   {}
func OutRes(r Res)   {}
func OutPtr(r *Res)  {}
func OutLeaf(l Leaf) {}

func Make(a, v string) Res        { return Res{} }
func MakePtr(a, v string) *Res    { return nil }
func Nested(a, v string) Res      { return Res{} }
func NestedPtr(a, v string) *Res  { return nil }
func ThroughP(a, v string) Res    { return Res{} }
func Pointed(a, v string) *Res    { return nil }
func Two(a, v string) (int, Res)  { return 0, Res{} }
func Any(a, v string) any         { return nil }
func FillF(a, v string, r *Res)   {}
func (c *Client) Set(a, v string) {}
func Move(r Res) Res              { return Res{} }

func wantValue() { r := Make("", Get()); Out(r.F) }
func noValue()   { r := Make("", Get()); Out(r.G) }

func wantPointer() { Out(MakePtr("", Get()).F) }
func noPointer()   { Out(MakePtr("", Get()).G) }

func wantNested()    { Out(Nested("", Get()).In.G) }
func noNested()      { Out(Nested("", Get()).In.H) }
func wantNestedPtr() { Out(NestedPtr("", Get()).In.G) }
func noNestedPtr()   { Out(NestedPtr("", Get()).In.H) }

// the field on the way is a pointer
func wantThroughP() { Out(ThroughP("", Get()).P.G) }
func noThroughP()   { Out(ThroughP("", Get()).P.H) }

// the field that is written is a pointer
func wantPointed() { Out(*Pointed("", Get()).S) }
func noPointed()   { Out(Pointed("", Get()).G) }

func wantSecond() { _, r := Two("", Get()); Out(r.F) }
func noSecond()   { _, r := Two("", Get()); Out(r.G) }

func wantAssertPtr() { Out(Any("", Get()).(*Res).F) }
func noAssertPtr()   { Out(Any("", Get()).(*Res).G) }
func wantAssert()    { Out(Any("", Get()).(Res).F) }
func noAssert()      { Out(Any("", Get()).(Res).G) }

func wantWhole()        { OutRes(Make("", Get())) }
func wantWholePointer() { OutPtr(MakePtr("", Get())) }
func wantWholeNested()  { OutLeaf(Nested("", Get()).In) }

func wantFromField() { Out(Move(Res{F: Get()}).F) }
func noFromField()   { Out(Move(Res{G: Get()}).F) }
func noFromFieldTo() { Out(Move(Res{F: Get()}).G) }

func wantStored() {
	var b Box
	b.R = Make("", Get())
	Out(b.R.F)
}
func noStored() {
	var b Box
	b.R = Make("", Get())
	Out(b.R.G)
}
func wantSlice() {
	rs := []*Res{MakePtr("", Get())}
	Out(rs[0].F)
}
func noSlice() {
	rs := []*Res{MakePtr("", Get())}
	Out(rs[0].G)
}
func wantMap() {
	m := map[string]Res{"k": Make("", Get())}
	Out(m["k"].F)
}
func noMap() {
	m := map[string]Res{"k": Make("", Get())}
	Out(m["k"].G)
}

func viaMake(v string) Res     { return Make("", v) }
func viaMakePtr(v string) *Res { return MakePtr("", v) }
func viaFill(v string, r *Res) { FillF("", v, r) }

func wantWrapper()    { Out(viaMake(Get()).F) }
func noWrapper()      { Out(viaMake(Get()).G) }
func wantWrapperPtr() { Out(viaMakePtr(Get()).F) }
func noWrapperPtr()   { Out(viaMakePtr(Get()).G) }

func wantArg() {
	var r Res
	FillF("", Get(), &r)
	Out(r.F)
}
func noArg() {
	var r Res
	FillF("", Get(), &r)
	Out(r.G)
}
func wantArgWrapper() {
	var r Res
	viaFill(Get(), &r)
	Out(r.F)
}
func noArgWrapper() {
	var r Res
	viaFill(Get(), &r)
	Out(r.G)
}
func wantArgLoaded() {
	rs := []*Res{{}}
	FillF("", Get(), rs[0])
	Out(rs[0].F)
}
func noArgLoaded() {
	rs := []*Res{{}}
	FillF("", Get(), rs[0])
	Out(rs[0].G)
}

func wantRecv() {
	c := &Client{}
	c.Set("", Get())
	Out(c.Addr)
}
func noRecv() {
	c := &Client{}
	c.Set("", Get())
	Out(c.Name)
}

func keep(r *Res) { _ = r.F + r.G + r.In.G + r.In.H + r.P.G + r.P.H + *r.S }
