// Package selfcopy: a store that writes back a copy of what a parameter points to (`*a = *a`; `b := *a; b.Name = "k"; *a = b`) does
// not overwrite what the caller held there: a read that follows still sees it (internal/taint/strongparam.go). A store of another value
// does overwrite it.
package selfcopy

import "example.com/cases/lib"

type Box struct{ V string }

type Conf struct {
	P    *Box
	M    map[string]string
	S    []string
	I    any
	Name string
}

func newConf() *Conf {
	return &Conf{P: &Box{}, M: map[string]string{}, S: make([]string, 1), I: &Box{}}
}

func self(a *Conf) {
	*a = *a
	lib.Sink(a.P.V) // @sink(self)
}

func Self() {
	c := newConf()
	c.P.V = lib.Source() // @source(self)
	self(c)
}

func edit(a *Conf) {
	b := *a
	b.Name = "k"
	*a = b
	lib.Sink(a.P.V) // @sink(ptr)
}

func Pointer() {
	c := newConf()
	c.P.V = lib.Source() // @source(ptr)
	edit(c)
}

func editMap(a *Conf) {
	b := *a
	b.Name = "k"
	*a = b
	lib.Sink(a.M["k"]) // @sink(map)
}

func Map() {
	c := newConf()
	c.M["k"] = lib.Source() // @source(map)
	editMap(c)
}

func editSlice(a *Conf) {
	b := *a
	b.Name = "k"
	*a = b
	lib.Sink(a.S[0]) // @sink(slice)
}

func Slice() {
	c := newConf()
	c.S[0] = lib.Source() // @source(slice)
	editSlice(c)
}

func editIface(a *Conf) {
	b := *a
	b.Name = "k"
	*a = b
	lib.Sink(a.I.(*Box).V) // @sink(iface)
}

func Iface() {
	c := newConf()
	c.I.(*Box).V = lib.Source() // @source(iface)
	editIface(c)
}

func FieldKept() {
	c := newConf()
	c.I = lib.Source() // @source(field)
	keepField(c)
}

func keepField(a *Conf) {
	b := *a
	b.Name = "k"
	*a = b
	lib.SinkAny(a.I) // @sink(field)
}

// through two calls
func inner(a *Conf) {
	b := *a
	b.Name = "k"
	*a = b
}

func outer(a *Conf) {
	inner(a)
	lib.Sink(a.P.V) // @sink(two)
}

func Two() {
	c := newConf()
	c.P.V = lib.Source() // @source(two)
	outer(c)
}

func Caller() {
	c := newConf()
	c.P.V = lib.Source() // @source(caller)
	inner(c)
	lib.Sink(c.P.V) // @sink(caller)
}

func edited(b Conf) Conf {
	b.Name = "k"
	return b
}

func viaResult(a *Conf) {
	*a = edited(*a)
	lib.Sink(a.P.V) // @sink(result)
}

func ViaResult() {
	c := newConf()
	c.P.V = lib.Source() // @source(result)
	viaResult(c)
}

type Outer struct{ In Conf }

func nested(a *Outer) {
	b := a.In
	b.Name = "k"
	a.In = b
	lib.Sink(a.In.P.V) // @sink(nested)
}

func Nested() {
	o := &Outer{In: *newConf()}
	o.In.P.V = lib.Source() // @source(nested)
	nested(o)
}

func selfName(a *Conf) {
	*a = *a
	lib.Sink(a.Name) // @sink(name)
}

func SelfName() {
	c := newConf()
	c.Name = lib.Source() // @source(name)
	selfName(c)
}

// another value takes the place of the whole: what the caller held there is gone
func replaced(a *Conf) {
	*a = Conf{}
	lib.Sink(a.Name)
}

func Replaced() {
	c := newConf()
	c.Name = lib.Source()
	replaced(c)
}

// a copy of another parameter's struct is another value too
func taken(a, other *Conf) {
	b := *other
	*a = b
	lib.Sink(a.Name)
}

func Taken() {
	c := newConf()
	c.Name = lib.Source()
	taken(c, newConf())
}

// the old value is only a part of the new one: the other fields are those of the new one
func wrapped(a *Conf) {
	*a = Conf{I: *a}
	lib.Sink(a.Name)
}

func Wrapped() {
	c := newConf()
	c.Name = lib.Source()
	wrapped(c)
}
