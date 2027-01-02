// Package selfcopy: a store that writes back a copy of what a parameter points to (`*a = *a`; `b := *a; b.Name = "k"; *a = b`) does
// not overwrite what the caller held there: a read that follows still sees it (internal/taint/strongparam.go). A store of another value
// does overwrite it.
package selfcopy

import (
	"strings"

	"example.com/cases/lib"
)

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

// the field that is read was written in the copy on the way to the write back: what the caller held there is gone
func cleaned(a *Conf) {
	b := *a
	b.Name = "ok"
	b.S = nil
	*a = b
	lib.Sink(a.Name)
}

func Cleaned() {
	c := newConf()
	c.Name = lib.Source()
	cleaned(c)
}

func (c Conf) named() Conf {
	c.Name = "ok"
	return c
}

func byResult(a *Conf) {
	*a = a.named()
	lib.Sink(a.Name)
}

func ByResult() {
	c := newConf()
	c.Name = lib.Source()
	byResult(c)
}

// each of the following keeps the flow: one thing that the two above need is not so

func oneBranch(a *Conf, f bool) {
	b := *a
	if f {
		b.Name = "ok"
	}
	*a = b
	lib.Sink(a.Name) // @sink(branch) @noted
}

func OneBranch() {
	c := newConf()
	c.Name = lib.Source() // @source(branch)
	oneBranch(c, len(c.S) > 0)
}

func touch(*Conf) {}

func calledBetween(a *Conf) {
	b := *a
	b.Name = "ok"
	touch(&b)
	*a = b
	lib.Sink(a.Name) // @sink(call) @noted
}

func CalledBetween() {
	c := newConf()
	c.Name = lib.Source() // @source(call)
	calledBetween(c)
}

func throughAlias(a *Conf) {
	b := *a
	p := &b.Name
	b.Name = "ok"
	*p = a.Name
	*a = b
	lib.Sink(a.Name) // @sink(alias) @noted
}

func ThroughAlias() {
	c := newConf()
	c.Name = lib.Source() // @source(alias)
	throughAlias(c)
}

func putBack(a *Conf) {
	b := *a
	b.Name = "ok"
	b.Name = a.Name
	*a = b
	lib.Sink(a.Name) // @sink(back)
}

func PutBack() {
	c := newConf()
	c.Name = lib.Source() // @source(back)
	putBack(c)
}

func (c Conf) namedIf(f bool) Conf {
	if f {
		c.Name = "ok"
		return c
	}
	return c
}

func byResultIf(a *Conf) {
	*a = a.namedIf(len(a.S) > 0)
	lib.Sink(a.Name) // @sink(resultif) @noted
}

func ByResultIf() {
	c := newConf()
	c.Name = lib.Source() // @source(resultif)
	byResultIf(c)
}

// the whole is read, not the field that was written
func wholeRead(a *Conf) {
	b := *a
	b.Name = "ok"
	*a = b
	v := *a
	lib.Sink(v.Name) // @sink(whole) @noted
}

func WholeRead() {
	c := newConf()
	c.Name = lib.Source() // @source(whole)
	wholeRead(c)
}

// a field that points to something is given again what it pointed to: what is pointed to is not followed
func sameBox(a *Conf) {
	b := *a
	b.P = a.P
	*a = b
	lib.Sink(a.P.V) // @sink(samebox) @noted
}

func SameBox() {
	c := newConf()
	c.P.V = lib.Source() // @source(samebox)
	sameBox(c)
}

// the first pass overwrites with the zero value, and a later one with a copy of that: which one is read is not told
func looped(a *Conf) {
	var b Conf
	for range 2 {
		*a = b
		lib.Sink(a.Name) // @sink(loop) @noted
		b = *a
	}
}

func Looped() {
	c := newConf()
	c.Name = lib.Source() // @source(loop)
	looped(c)
}

func copiedInLoop(a *Conf) {
	for range 2 {
		b := *a
		*a = b
		lib.Sink(a.Name) // @sink(local)
	}
}

func CopiedInLoop() {
	c := newConf()
	c.Name = lib.Source() // @source(local)
	copiedInLoop(c)
}

func someBranch(a *Conf, f bool) {
	var b Conf
	if f {
		b = *a
	}
	*a = b
	lib.Sink(a.Name) // @sink(some) @noted
}

func SomeBranch() {
	c := newConf()
	c.Name = lib.Source() // @source(some)
	someBranch(c, len(c.S) > 0)
}

func trimmed(p *string) {
	*p = strings.TrimSpace(*p)
	lib.Sink(*p) // @sink(trim)
}

func Trimmed() {
	s := lib.Source() // @source(trim)
	trimmed(&s)
}

// a field of another variable of the same type is not a field of the copy
func otherVar(a *Conf) {
	b := *a
	b.I = nil
	var d Conf
	d.Name = "ok"
	*a = b
	lib.Sink(a.Name) // @sink(other)
	lib.SinkAny(d)
}

func OtherVar() {
	c := newConf()
	c.Name = lib.Source() // @source(other)
	otherVar(c)
}

// a model says that the result is what the receiver is, beside what the body does
func (c Conf) modelled() Conf {
	c.Name = "ok"
	return c
}

func byModel(a *Conf) {
	*a = a.modelled()
	lib.Sink(a.Name) // @sink(model) @noted
}

func ByModel() {
	c := newConf()
	c.Name = lib.Source() // @source(model)
	byModel(c)
}

// a deferred call of the callee puts the old value back after the field was written
func (c Conf) restored() (r Conf) {
	defer func() { r = c }()
	r = c
	r.Name = "ok"
	return r
}

func byDeferred(a *Conf) {
	*a = a.restored()
	lib.Sink(a.Name) // @sink(deferred) @noted
}

func ByDeferred() {
	c := newConf()
	c.Name = lib.Source() // @source(deferred)
	byDeferred(c)
}

// both ways give the copy
func eitherCopy(a *Conf, f bool) {
	b := *a
	if f {
		b = *a
	}
	*a = b
	lib.Sink(a.Name) // @sink(either)
}

func EitherCopy() {
	c := newConf()
	c.Name = lib.Source() // @source(either)
	eitherCopy(c, len(c.S) > 0)
}

// the field is written deeper than the walk goes
func (c Conf) deep1() Conf { return c.deep2() }
func (c Conf) deep2() Conf { return c.deep3() }
func (c Conf) deep3() Conf { return c.deep4() }
func (c Conf) deep4() Conf { c.Name = "ok"; return c }

func byDeep(a *Conf) {
	*a = a.deep1()
	lib.Sink(a.Name) // @sink(deep) @noted
}

func ByDeep() {
	c := newConf()
	c.Name = lib.Source() // @source(deep)
	byDeep(c)
}

// the copy is the second result of a call
func second(c Conf) (Conf, Conf) { return Conf{}, c }

func bySecond(a *Conf) {
	_, v := second(*a)
	*a = v
	lib.Sink(a.Name) // @sink(second) @noted
}

func BySecond() {
	c := newConf()
	c.Name = lib.Source() // @source(second)
	bySecond(c)
}

// a later store puts the old value back: the one just before the read decides
func oldBack(a *Conf) {
	old := *a
	b := *a
	b.Name = "ok"
	*a = b
	*a = old
	lib.Sink(a.Name) // @sink(old)
}

func OldBack() {
	c := newConf()
	c.Name = lib.Source() // @source(old)
	oldBack(c)
}

// which function gives the copy back is decided at run time
type namer interface{ named() Conf }

func byInterface(a *Conf) {
	var n namer = *a
	*a = n.named()
	lib.Sink(a.Name) // @sink(iface2) @noted
}

func ByInterface() {
	c := newConf()
	c.Name = lib.Source() // @source(iface2)
	byInterface(c)
}
