// Package fromfield holds calls of functions whose model moves only a field of an argument or of the receiver
// (`from: arg0.URL`). The bodies give nothing back: what moves is what the model says. A function named want... has a
// finding, and one named no... has none.
package fromfield

type Inner struct{ URL, Other string }

type Base struct{ Host, Port string }

type Req struct {
	Base
	In         Inner
	URL, Other string
	value      string
}

type Dst struct{ S string }

type Client struct{ Addr, Name string }

func Get() string    { return "" }
func GetReq() Req    { return Req{} }
func GetPtr() *Req   { return nil }
func Out(s string)   {}
func OutDst(d *Dst)  {}
func OutC(c *Client) {}

func URLOf(r Req) string            { return "" }
func URLPtr(r *Req) string          { return "" }
func NestedOf(r Req) string         { return "" }
func HostOf(r Req) string           { return "" }
func PromotedOf(r Req) string       { return "" }
func ValueOf(r Req) string          { return "" }
func Second(r Req) (int, string)    { return 0, "" }
func Into(r Req, d *Dst)            {}
func (c *Client) Addr_() string     { return "" }
func (c Client) AddrValue() string  { return "" }
func Copy(dst *Client, src *Client) {}
func (c *Client) Take(r Req)        {}

func wantValue() { Out(URLOf(Req{URL: Get()})) }
func noValue()   { Out(URLOf(Req{Other: Get()})) }

func wantPointer() { Out(URLPtr(&Req{URL: Get()})) }
func noPointer()   { Out(URLPtr(&Req{Other: Get()})) }

func wantStored() {
	var r Req
	r.URL = Get()
	Out(URLOf(r))
}
func noStored() {
	var r Req
	r.Other = Get()
	Out(URLOf(r))
}

func wantNested() { Out(NestedOf(Req{In: Inner{URL: Get()}})) }
func noNested()   { Out(NestedOf(Req{In: Inner{Other: Get()}, URL: Get()})) }

func wantEmbedded() { Out(HostOf(Req{Base: Base{Host: Get()}})) }
func noEmbedded()   { Out(HostOf(Req{Base: Base{Port: Get()}})) }

// A promoted name is not the path of the field (it is Base.Host), for a flow as for a sink that names a field.
func noPromoted() { Out(PromotedOf(Req{Base: Base{Host: Get()}})) }

func wantQuoted() { Out(ValueOf(Req{value: Get()})) }
func noQuoted()   { Out(ValueOf(Req{URL: Get()})) }

func wantRecv() {
	c := &Client{Addr: Get()}
	Out(c.Addr_())
}
func noRecv() {
	c := &Client{Name: Get()}
	Out(c.Addr_())
}
func wantRecvValue() { Out(Client{Addr: Get()}.AddrValue()) }
func noRecvValue()   { Out(Client{Name: Get()}.AddrValue()) }

func wantWhole()        { Out(URLOf(GetReq())) }
func wantWholePointer() { Out(URLPtr(GetPtr())) }
func wantWholeNested()  { Out(NestedOf(GetReq())) }

func viaURL(r Req) string       { return URLOf(r) }
func viaPtr(r *Req) string      { return URLPtr(r) }
func viaTwice(r Req) string     { return viaURL(r) }
func viaNested(in Inner) string { return NestedOf(Req{In: in}) }

func wantWrapper()    { Out(viaURL(Req{URL: Get()})) }
func noWrapper()      { Out(viaURL(Req{Other: Get()})) }
func wantWrapperPtr() { Out(viaPtr(&Req{URL: Get()})) }
func noWrapperPtr()   { Out(viaPtr(&Req{Other: Get()})) }
func wantTwice()      { Out(viaTwice(Req{URL: Get()})) }
func noTwice()        { Out(viaTwice(Req{Other: Get()})) }
func wantWrapped()    { Out(viaNested(Inner{URL: Get()})) }
func noWrapped()      { Out(viaNested(Inner{Other: Get()})) }
func wantWrapWhole()  { Out(viaURL(GetReq())) }

func wantSecond() {
	_, s := Second(Req{URL: Get()})
	Out(s)
}
func noSecond() {
	_, s := Second(Req{Other: Get()})
	Out(s)
}

func wantInto() {
	var d Dst
	Into(Req{URL: Get()}, &d)
	Out(d.S)
}
func noInto() {
	var d Dst
	Into(Req{Other: Get()}, &d)
	Out(d.S)
}

func wantCopy() {
	var c Client
	Copy(&c, &Client{Addr: Get()})
	Out(c.Name)
}
func noCopy() {
	var c Client
	Copy(&c, &Client{Name: Get()})
	Out(c.Name)
}

func wantToRecv() {
	var c Client
	c.Take(Req{URL: Get()})
	Out(c.Name)
}
func noToRecv() {
	var c Client
	c.Take(Req{Other: Get()})
	Out(c.Name)
}
