// Writes whose destination the analysis cannot tell, or only in part: each either has the finding (// @found on the line of
// the source) or a note: `// @note` on the line of the write whose destination is not told, `// @unmodeled` where the note
// of a call with no model already says it. A function with neither mark writes to what the function itself made, or what the
// caller gives, and has no note.
package lostdest

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"example.com/cases/lib"
)

type obj struct{ v, w string }
type pair struct{ first, second *obj }
type cell[T any] struct{ p T }

// 1: a pointer asserted out of an interface.
func fill(x any, s string) { p := x.(*obj); p.v = s }

func Asserted() {
	o := &obj{}
	fill(o, lib.Source()) // @found
	lib.Sink(o.v)
}

func fillT[T interface{ *obj }](x any, s string) {
	p := x.(T)
	(*obj)(p).v = s
}

func AssertedGeneric() {
	o := &obj{}
	fillT[*obj](o, lib.Source()) // @found
	lib.Sink(o.v)
}

// 2: a field read and chosen by a branch.
func choose(h *pair, c bool, s string) {
	p := h.first
	if c {
		p = h.second
	}
	p.v = s
}

func Chosen() {
	a, b := &obj{}, &obj{}
	h := &pair{a, b}
	choose(h, len(a.w) > 0, lib.Source()) // @found
	lib.Sink(a.v)
}

func ChosenLocal() {
	a, b := &obj{}, &obj{}
	h := pair{a, b}
	p := h.first
	if len(a.w) > 0 {
		p = h.second
	}
	p.v = lib.Source() // @found
	lib.Sink(a.v)
}

// 3: a pointer or a slice kept in a package variable.
var gp *obj
var gs []*obj

func PkgPointer() {
	o := &obj{}
	gp = o
	gp.v = lib.Source() // @note
	lib.Sink(o.v)
}

func setG(s string) { gp.v = s } // @note

func PkgPointerFn() {
	o := &obj{}
	gp = o
	setG(lib.Source())
	lib.Sink(o.v)
}

func PkgSlice() {
	o := &obj{}
	gs = []*obj{o}
	gs[0].v = lib.Source() // @note
	lib.Sink(o.v)
}

// 4: a destination held in any.
func MergeAny(c bool) {
	a, b := &strings.Builder{}, &bytes.Buffer{}
	var w any = a
	if c {
		w = b
	}
	fmt.Fprint(w.(io.Writer), lib.Source()) // @note
	lib.Sink(a.String())
}

func DoublePtr() {
	o := &obj{}
	p := o
	var x any = &p
	(*x.(**obj)).v = lib.Source() // @note
	lib.Sink(o.v)
}

type setter interface{ set(string) }

func (o *obj) set(s string) { o.v = s }

func OtherIface() {
	o := &obj{}
	var x any = o
	x.(setter).set(lib.Source()) // @note
	lib.Sink(o.v)
}

func Appended() {
	o := &obj{}
	var xs []any
	xs = append(xs, o)
	xs[0].(*obj).v = lib.Source() // @found
	lib.Sink(o.v)
}

func AppendedStr() {
	var s string
	var xs []any
	xs = append(xs, &s)
	fmt.Sscan(lib.Source(), xs...) // @found
	fmt.Scan(xs...)                // @unmodeled
	lib.Sink(s)
}

// 5: an alias through a function that returns its argument, or a value receiver.
func same(x any) any { return x }

func ReturnedAny() {
	o := &obj{}
	same(o).(*obj).v = lib.Source() // @note
	lib.Sink(o.v)
}

func id(p *obj) *obj { return p }

func ReturnedPtr() {
	o := &obj{}
	id(o).v = lib.Source() // @note
	lib.Sink(o.v)
}

type wrap struct{ p *obj }

func (w wrap) get() *obj { return w.p }

func ValueRecv() {
	o := &obj{}
	w := wrap{o}
	w.get().v = lib.Source() // @note
	lib.Sink(o.v)
}

// a package variable that holds what a function value or an interface method returns.
var gf, gm *obj

func fromFunc(f func() *obj) {
	gf = f()
	gf.v = lib.Source() // @note
}

func FromFunc() {
	o := &obj{}
	fromFunc(func() *obj { return o })
	lib.Sink(o.v)
}

type maker interface{ make() *obj }

type held struct{ o *obj }

func (h *held) make() *obj { return h.o }

func fromMethod(m maker) {
	gm = m.make()
	gm.v = lib.Source() // @note
}

func FromMethod() {
	o := &obj{}
	fromMethod(&held{o})
	lib.Sink(o.v)
}

// a variadic destination, of a source that fills its arguments and of a model.
var ga *obj

func ScanRows(r *sql.Rows) {
	o := &obj{}
	ga = o
	r.Scan(&ga.v) // @note
	lib.Sink(o.v)
}

func ScanString() {
	o := &obj{}
	ga = o
	fmt.Sscanf(lib.Source(), "%s", &ga.w) // @note
	lib.Sink(o.w)
}

// 6: a copy of a struct value of a package variable.
var gv2 pair

func CopiedGlobal() {
	o := &obj{}
	gv2 = pair{first: o}
	g := gv2
	g.first.v = lib.Source() // @note
	lib.Sink(o.v)
}

func writeFirst(p pair, s string) { p.first.v = s }

func PassedGlobal() {
	o := &obj{}
	gv2 = pair{first: o}
	writeFirst(gv2, lib.Source()) // @note
	lib.Sink(o.v)
}

// 7: io.MultiWriter and io.TeeReader.
func Multi() {
	var b bytes.Buffer
	w := io.MultiWriter(&b) // @unmodeled
	fmt.Fprint(w, lib.Source())
	lib.Sink(b.String())
}

func MultiParam(a, b io.Writer) {
	io.MultiWriter(a, b).Write([]byte(lib.Source())) // @unmodeled
}

func MultiCaller() {
	var a, b bytes.Buffer
	MultiParam(&a, &b)
	lib.Sink(a.String())
}

func Tee() {
	var b bytes.Buffer
	r := io.TeeReader(strings.NewReader(lib.Source()), &b) // @unmodeled
	io.ReadAll(r)
	lib.Sink(b.String())
}

// an object of the function put in an any and asserted out of it again.
func LocalAssert() {
	o := &obj{}
	var x any = o
	x.(*obj).v = lib.Source() // @note
	lib.Sink(o.v)
}

// What is not noted: a write to what the function made, to what a function that made it returns, a variable of the
// package written by its name, and a constant written through a reference of a variable of the package.
type box struct{ o obj }

var gbox box

func newObj() *obj { return &obj{} }

func NotNoted() {
	o := newObj()
	o.v = lib.Source() // @found
	lib.Sink(o.v)
	newObj().w = lib.Source()
	gbox.o.v = lib.Source()
	gp.w = "constant"
	local := map[string]string{}
	local["k"] = lib.Source()
}

// the same, the write made by a method of the asserted pointer.
func LocalAssertCall() {
	o := &obj{}
	var x any = o
	p := x.(*obj)
	p.set(lib.Source()) // @note
	lib.Sink(o.v)
}

// 8: a value that is not told, held in a field, an element or a variable that the write is made through.
var kept = &obj{}

func sharedAny() any { return kept }

type anyField struct{ x any }
type anyNest struct{ in anyField }
type anyPtr struct{ p *anyField }

func inField(h *anyField, s string)          { h.x.(*obj).v = s }
func inElem(xs []any, s string)              { xs[0].(*obj).v = s }
func inValue(m map[string]any, s string)     { m["k"].(*obj).v = s }
func inNest(h *anyNest, s string)            { h.in.x.(*obj).v = s }
func inPtr(h *anyPtr, s string)              { h.p.x.(*obj).v = s }
func inVal(h anyField, s string)             { h.x.(*obj).v = s }
func (h anyField) setv(s string)             { h.x.(*obj).v = s }
func inFirst(hs []anyField, s string)        { hs[0].x.(*obj).v = s }
func inKey(hs map[string]anyField, s string) { hs["a"].x.(*obj).v = s }
func inArray(xs *[1]any, s string)           { xs[0].(*obj).v = s }
func inDouble(h **anyField, s string)        { (*h).x.(*obj).v = s }

func HeldUnknown() {
	s := lib.Source()
	inField(&anyField{sharedAny()}, s)             // @note
	inElem([]any{sharedAny()}, s)                  // @note
	inValue(map[string]any{"k": sharedAny()}, s)   // @note
	inNest(&anyNest{in: anyField{sharedAny()}}, s) // @note
	inPtr(&anyPtr{&anyField{sharedAny()}}, s)      // @note
	lib.Sink(kept.v)
}

func HeldUnknownLater(v anyField) {
	s := lib.Source()
	m := map[string]any{}
	m["k"] = sharedAny()
	inValue(m, s) // @note
	var n anyNest
	n.in.x = sharedAny()
	inNest(&n, s) // @note
	var a [1]any
	a[0] = sharedAny()
	inArray(&a, s) // @note
	xs := []any{}
	for range 3 {
		xs = append(xs, sharedAny())
		xs = append(xs, xs...) // a slice appended to itself ends
	}
	inElem(xs, s) // @note
	v.x = sharedAny()
	w := v
	inField(&w, s) // @note
	p := &anyField{sharedAny()}
	inDouble(&p, s) // @note
	lib.Sink(kept.v)
}

func HeldUnknownValue() {
	s := lib.Source()
	inVal(anyField{sharedAny()}, s) // @note
	h := anyField{sharedAny()}
	h.setv(s)                                               // @note
	inFirst([]anyField{{sharedAny()}}, s)                   // @note
	inFirst(append([]anyField{}, anyField{sharedAny()}), s) // @note
	inKey(map[string]anyField{"a": {sharedAny()}}, s)       // @note
	lib.Sink(kept.v)
}

type anyEmbed struct{ anyField }

type anyTree struct {
	x    any
	kids []anyTree
}

func inTree(t anyTree, s string) { t.x.(*obj).v = s }

// a struct stored whole above the place that is written, and a struct value that reaches the call by a copy.
func HeldUnknownCopy() {
	s := lib.Source()
	n := anyNest{anyField{sharedAny()}}
	inVal(n.in, s)    // @note
	n.in.setv(s)      // @note
	inField(&n.in, s) // @note
	h := anyField{sharedAny()}
	json.Unmarshal([]byte(s), &h.x) // @note
	lib.Sink(kept.v)
}

func HeldUnknownRange() {
	s := lib.Source()
	for _, h := range map[string]anyField{"a": {sharedAny()}} {
		inVal(h, s) // @note
	}
	e := anyEmbed{anyField{sharedAny()}}
	e.setv(s) // @note
	lib.Sink(kept.v)
}

func HeldUnknownBranch() {
	s := lib.Source()
	h := anyField{sharedAny()}
	g := anyField{}
	if len(s) > 0 {
		g = h
	}
	inVal(g, s) // @note
	t := anyTree{x: sharedAny()}
	t.kids = []anyTree{t}
	for range 3 {
		t = t.kids[0] // a struct copied out of itself ends
	}
	inTree(t, s) // @note
	lib.Sink(kept.v)
}

func HeldKnownCopy() {
	o := &obj{}
	n := anyNest{anyField{o}}
	inVal(n.in, lib.Source()) // @found
	n.in.setv(lib.Source())   // @found
	inField(&n.in, lib.Source())
	h := anyField{o}
	json.Unmarshal([]byte(lib.Source()), &h.x)
	for _, r := range map[string]anyField{"a": {o}} {
		inVal(r, lib.Source())
	}
	e := anyEmbed{anyField{o}}
	e.setv(lib.Source())
	g := anyField{}
	if len(o.w) > 0 {
		g = h
	}
	inVal(g, lib.Source())
	lib.Sink(o.v)
}

// A store that comes after a write, which a later turn of the loop goes through, is judged at that write too.
func HeldStoredLater(n int) {
	s := lib.Source()
	h := anyField{&obj{}}
	for range n {
		inVal(h, s) // @note
		h = anyField{sharedAny()}
	}
	lib.Sink(kept.v)
}

// Two struct values copied from each other: the search from the first goes through the second and back before it meets the
// value, and the second must still be judged when it is written through.
func HeldCopiedRound(n int) {
	s := lib.Source()
	var a, b anyField
	for range n {
		b = a
		a = b
	}
	a.x = sharedAny()
	inVal(a, s) // @note
	inVal(b, s) // @note
	lib.Sink(kept.v)
}

func HeldUnknownModel() {
	b := []byte(lib.Source())
	x := sharedAny()
	json.Unmarshal(b, &x) // @note
	h := &anyField{sharedAny()}
	json.Unmarshal(b, &h.x) // @note
	y := sharedAny()
	fmt.Sscan(string(b), &y) // @note
	lib.Sink(kept.v)
}

func HeldKnown() {
	o := &obj{}
	inField(&anyField{o}, lib.Source()) // @found
	inElem([]any{o}, lib.Source())      // @found
	inValue(map[string]any{"k": o}, lib.Source())
	inNest(&anyNest{in: anyField{o}}, lib.Source())
	inPtr(&anyPtr{&anyField{o}}, lib.Source())
	inVal(anyField{o}, lib.Source()) // @found
	k := anyField{o}
	k.setv(lib.Source()) // @found
	inFirst([]anyField{{o}}, lib.Source())
	inKey(map[string]anyField{"a": {o}}, lib.Source())
	var x any = o
	json.Unmarshal([]byte(lib.Source()), &x)
	// a variable that holds nothing gets a new object
	var z any
	json.Unmarshal([]byte(lib.Source()), &z)
	lib.Sink(o.v)
}

// 9: what a function that makes an object is given, written through the object.
type box2 struct{ w io.Writer }

func newBox(w io.Writer) *box2 { return &box2{w} }

func (b *box2) put(s string) { io.WriteString(b.w, s) }

type page struct{ out io.Writer }

var buffers = map[string]*bytes.Buffer{"a": {}}

func buffer() *bytes.Buffer { return buffers["a"] }

func MadeOfField() {
	var b bytes.Buffer
	p := &page{&b}
	x := newBox(p.out)
	fmt.Fprint(x.w, lib.Source()) // @note
	lib.Sink(b.String())
}

func MadeOfFieldMethod() {
	var b bytes.Buffer
	p := &page{&b}
	newBox(p.out).put(lib.Source()) // @note
	lib.Sink(b.String())
}

func MadeOfReturned() {
	x := newBox(buffer())
	fmt.Fprint(x.w, lib.Source()) // @note
	lib.Sink(buffers["a"].String())
}

// only one branch is told.
func MadeOfBranch(c bool) {
	var a, b bytes.Buffer
	p := &page{&b}
	var w io.Writer = &a
	if c {
		w = p.out
	}
	x := newBox(w)
	fmt.Fprint(x.w, lib.Source()) // @note
	lib.Sink(b.String())
}

func wrapBox(b *box2) *page { return &page{b.w} }

func MadeOfMade() {
	var b bytes.Buffer
	p := &page{&b}
	x := wrapBox(newBox(p.out))
	fmt.Fprint(x.out, lib.Source()) // @note
	lib.Sink(b.String())
}

type relayed struct{ w io.Writer }

func newRelayed(w io.Writer) *relayed { return &relayed{w} }

func (r *relayed) Write(p []byte) (int, error) { return r.w.Write(p) }

// what is made is passed on as an interface.
func MadeOfMadeInterface() {
	var b bytes.Buffer
	p := &page{&b}
	x := newBox(newRelayed(p.out))
	fmt.Fprint(x.w, lib.Source()) // @note
	lib.Sink(b.String())
}

// two made objects joined by a branch, passed on by pointer.
func JoinedMadePassed(c bool) {
	var b, d bytes.Buffer
	p, q := &page{&b}, &page{&d}
	w := newBox(p.out)
	if c {
		w = newBox(q.out)
	}
	x := newOuter(w)
	fmt.Fprint(x.in.w, lib.Source()) // @note
	lib.Sink(b.String())
}

type outer struct{ in *box2 }

func newOuter(b *box2) *outer { return &outer{b} }

// all told: no note.
func MadeOfTold(c bool, given io.Writer) {
	var a, b bytes.Buffer
	x := newBox(&b)
	fmt.Fprint(x.w, lib.Source())
	var w io.Writer = &a
	if c {
		w = &b
	}
	newBox(w).put(lib.Source())
	newBox(given).put(lib.Source())
	lib.Sink(b.String())
}

// 10: a branch that joins what is not told with what is.
var objs = map[string]*obj{"a": {}}

func getObj(k string) *obj { return objs[k] }

func JoinedReturned(c bool) {
	x := getObj("a")
	if c {
		x = getObj("b")
	}
	x.v = lib.Source() // @note
	lib.Sink(objs["a"].v)
}

func JoinedMade(c bool) {
	x := newObj()
	if c {
		x = newObj()
	}
	x.v = lib.Source() // @found
	lib.Sink(x.v)
}

// 11: one value met twice in a search, asked in two ways: the second question has its own answer.
var ownObj = &obj{}

type holder struct{ p *obj }

func wrapObj(p *obj) *holder      { return &holder{p} }
func setAny(h anyField, s string) { h.x.(*obj).v = s }
func AskedTwice(c bool) {
	g := ownObj
	a := anyField{wrapObj(g)}
	b := anyField{g}
	h := a
	if c {
		h = b
	}
	setAny(h, lib.Source()) // @note
	setAny(b, lib.Source()) // @note
	lib.Sink(ownObj.v)
}

type node struct {
	next *node
	v    string
}

var headNode = &node{}

func getNode() *node        { return headNode }
func newNode(n *node) *node { return &node{next: n} }
func AskedRoundALoop(c int) {
	x := newNode(getNode())
	for i := 0; i < c; i++ {
		x = x.next
	}
	x.v = lib.Source() // @note
	lib.Sink(headNode.v)
}

type keeper struct {
	in any
	o  *obj
}

func makeAny() any       { return &obj{} }
func keep(x any) *keeper { return &keeper{in: x} }

func look(*any) {}

// the value is asked about as what is stored, then as the object of an interface that a constructor is given.
func AskedAsInterface() {
	x := makeAny()
	var v any
	v = x
	v = keep(x)
	fill(v, lib.Source()) // @note
	look(&v)
}
