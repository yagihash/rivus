// Package main of the case: values of different kinds in one container are told apart by the constant in their kind field,
// also across functions (internal/taint/kindtag.go). Every function has its own type, as a type is given up as a whole. A function whose
// name ends in F has a flow that must be found, and one that ends in C has none.
package main

import (
	"encoding/json"
	"reflect"
	"strconv"

	"example.com/cases/lib"
)

func main() {}

type frame struct {
	Kind int
	T    string
}

// the source is in the kind 1; the arm of the kind 2 reads its own value
func SwitchC() {
	c := make(chan frame, 2)
	c <- frame{Kind: 1, T: lib.Source()}
	c <- frame{Kind: 2, T: "x"}
	f := <-c
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

func SwitchF() {
	c := make(chan frame, 2)
	c <- frame{Kind: 1, T: lib.Source()}
	c <- frame{Kind: 2, T: "x"}
	f := <-c
	switch f.Kind {
	case 1:
		lib.Sink(f.T)
	case 2:
	}
}

// outside a branch every kind is read
func OutsideF() {
	c := make(chan frame, 1)
	c <- frame{Kind: 1, T: lib.Source()}
	f := <-c
	lib.Sink(f.T)
}

// the else of the comparison is not narrowed
func ElseF() {
	c := make(chan frame, 1)
	c <- frame{Kind: 1, T: lib.Source()}
	f := <-c
	if f.Kind == 2 {
		return
	}
	lib.Sink(f.T)
}

// a kind that is not a constant is written with no tag
func UnknownKindF(n int) {
	c := make(chan frame, 1)
	c <- frame{Kind: n, T: lib.Source()}
	f := <-c
	if f.Kind == 2 {
		lib.Sink(f.T)
	}
}

// no store of the kind: the zero value has no tag
func ZeroKindF() {
	c := make(chan frame, 1)
	c <- frame{T: lib.Source()}
	f := <-c
	if f.Kind == 0 {
		lib.Sink(f.T)
	}
}

// the variable is filled again in the arm: the kind that was compared is not that of the new value
func RefillF() {
	c := make(chan frame, 2)
	c <- frame{Kind: 1, T: "x"}
	c <- frame{Kind: 2, T: lib.Source()}
	f := <-c
	if f.Kind == 1 {
		f = <-c
		lib.Sink(f.T)
	}
}

// filled again between the load of the kind and the branch
func RefillBetweenF(b bool) {
	c := make(chan frame, 2)
	c <- frame{Kind: 2, T: lib.Source()}
	f := <-c
	k := f.Kind
	if b {
		f = <-c
	}
	if k == 1 {
		lib.Sink(f.T)
	}
}

// a tagged field that is written over is not found
func OverwriteC() {
	var f frame
	f.Kind = 1
	f.T = lib.Source()
	f.T = "x"
	lib.Sink(f.T)
}

type addrFrame struct {
	Kind int
	T    string
}

func read(p *string) { lib.Sink(*p) }

// the address of the field is read through
func AddrF() {
	c := make(chan addrFrame, 1)
	c <- addrFrame{Kind: 1, T: lib.Source()}
	f := <-c
	if f.Kind == 2 {
		return
	}
	read(&f.T)
}

func AddrKind(f addrFrame) int {
	if f.Kind == 1 {
		return 1
	}
	return 0
}

type convFrame struct {
	Kind int
	T    string
}

type otherFrame struct {
	Kind int
	T    string
}

// a conversion to another type with the same fields, which reads the field with no tags
func ConvertF() {
	f := convFrame{Kind: 1, T: lib.Source()}
	g := otherFrame(f)
	lib.Sink(g.T)
}

func ConvertKinds(f convFrame) int {
	if f.Kind == 1 {
		return 1
	}
	if f.Kind == 2 {
		return 2
	}
	return 0
}

type lateFrame struct {
	Kind int
	T    string
}

// the kind is written after the value is made
func LateKindF() {
	c := make(chan lateFrame, 1)
	f := lateFrame{Kind: 1, T: lib.Source()}
	f.Kind = 2
	c <- f
	g := <-c
	switch g.Kind {
	case 1:
	case 2:
		lib.Sink(g.T)
	}
}

type calleeFrame struct {
	Kind int
	T    string
}

func bump(f *calleeFrame) { f.Kind = 2 }

func CalleeKindF() {
	c := make(chan calleeFrame, 1)
	f := calleeFrame{Kind: 1, T: lib.Source()}
	bump(&f)
	c <- f
	g := <-c
	switch g.Kind {
	case 1:
	case 2:
		lib.Sink(g.T)
	}
}

type reflectFrame struct {
	Kind int
	T    string
}

func ReflectF() {
	c := make(chan reflectFrame, 2)
	c <- reflectFrame{Kind: 1, T: lib.Source()}
	f := <-c
	reflect.ValueOf(&f).Elem().Field(0).SetInt(2)
	c <- f
	g := <-c
	switch g.Kind {
	case 1:
	case 2:
		lib.Sink(g.T)
	}
}

type jsonFrame struct {
	Kind int
	T    string
}

func JSONF(b []byte) {
	c := make(chan jsonFrame, 2)
	c <- jsonFrame{Kind: 1, T: lib.Source()}
	f := <-c
	_ = json.Unmarshal(b, &f)
	c <- f
	g := <-c
	switch g.Kind {
	case 1:
	case 2:
		lib.Sink(g.T)
	}
}

type header struct{ Kind int }

type embedFrame struct {
	header
	T string
}

func EmbedF(n int) {
	f := embedFrame{header: header{Kind: 1}, T: lib.Source()}
	f.header.Kind = n
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type modelFrame struct {
	Kind int
	T    string
}

// a sink that names the field sees the tagged cells
func sinkT(f modelFrame) {}

func ModelF() {
	f := modelFrame{Kind: 1, T: lib.Source()}
	sinkT(f)
}

func ModelKinds(f modelFrame) int {
	if f.Kind == 1 {
		return 1
	}
	if f.Kind == 2 {
		return 2
	}
	return 0
}

// the value is given on to a callee and back
type passFrame struct {
	Kind int
	T    string
}

func pass(f passFrame) passFrame { return f }

func show(f passFrame) {
	if f.Kind == 1 {
		lib.Sink(f.T)
	}
}

func PassF() {
	show(pass(passFrame{Kind: 1, T: lib.Source()}))
}

func PassKinds(f passFrame) int {
	if f.Kind == 2 {
		return 2
	}
	return 0
}

// an element of a slice literal, which the cells of keyed elements are for
type keyedFrame struct {
	Kind string
	T    string
}

func KeyedC() {
	es := []keyedFrame{{"a", lib.Source()}, {"b", "x"}}
	for _, e := range es {
		if e.Kind == "a" {
		}
		if e.Kind == "b" {
			lib.Sink(e.T)
		}
	}
}

type keyedCopy struct {
	Kind string
	T    string
}

// the cells of keyed elements (keyedelem.go) are for this type, so it has no tags: the two together would lose the flow
func KeyedCopyF() {
	es := make([]keyedCopy, 2)
	a := keyedCopy{Kind: "a", T: lib.Source()}
	b := keyedCopy{Kind: "b", T: "x"}
	es[0] = a
	es[1] = b
	for _, e := range es {
		if e.Kind == "a" {
			lib.Sink(e.T)
		}
		if e.Kind == "b" {
			lib.Sink("b")
		}
	}
}

type oneFrame struct {
	Kind int
	T    string
}

// a field compared with one constant only tells no kinds apart: no tags, so the flow is still found
func OneKindF() {
	c := make(chan oneFrame, 1)
	c <- oneFrame{Kind: 1, T: lib.Source()}
	f := <-c
	if f.Kind == 2 {
		lib.Sink(f.T)
	}
}

// across functions, a tagged value is read by what a callee makes and reads
type wireFrame struct {
	Kind int
	T    string
}

type queue struct {
	in  []wireFrame
	pos int
}

func (q *queue) push(f wireFrame) { q.in = append(q.in, f) }

func (q *queue) read() wireFrame {
	f := q.in[q.pos]
	q.pos++
	return f
}

func made(s string) wireFrame { return wireFrame{Kind: 1, T: s} }

func text(f wireFrame) string { return f.T }

func QueueF() {
	q := &queue{}
	q.push(wireFrame{Kind: 1, T: lib.Source()})
	q.push(wireFrame{Kind: 2, T: "x"})
	f := q.read()
	switch f.Kind {
	case 1:
		lib.Sink(f.T)
	case 2:
	}
}

func MadeF() {
	f := made(lib.Source())
	if f.Kind == 1 {
		lib.Sink(f.T)
	}
}

func WholeF() {
	lib.Sink(text(wireFrame{Kind: 1, T: lib.Source()}))
}

// a tagged value in a container, read through a pointer to the element
func PointerF() {
	es := []*wireFrame{}
	f := wireFrame{Kind: 1, T: lib.Source()}
	es = append(es, &f)
	p := es[0]
	if p.Kind == 1 {
		lib.Sink(p.T)
	}
}

type refillFrame struct {
	Kind int
	T    string
}

// the variable is filled with a value of another kind, and then its field is written: not the kind it was made with
func ReassignF() {
	c := make(chan refillFrame, 2)
	c <- refillFrame{Kind: 2}
	var f refillFrame
	f.Kind = 1
	f = <-c
	f.T = lib.Source()
	c <- f
	g := <-c
	switch g.Kind {
	case 1:
	case 2:
		lib.Sink(g.T)
	}
}

type overFrame struct {
	Kind int
	T    string
}

// the field of a received value is written over
func OverwriteCopyC() {
	c := make(chan overFrame, 1)
	c <- overFrame{Kind: 1, T: lib.Source()}
	g := <-c
	g.T = "x"
	lib.Sink(g.T)
}

func OverKinds(f overFrame) int {
	if f.Kind == 1 {
		return 1
	}
	if f.Kind == 2 {
		return 2
	}
	return 0
}

type paramFrame struct {
	Kind int
	T    string
}

// the field of the caller's object is written over before it is read
func clearParam(p *paramFrame) {
	p.T = "x"
	lib.Sink(p.T)
}

func OverwriteParamC() {
	c := make(chan paramFrame, 1)
	c <- paramFrame{Kind: 1, T: lib.Source()}
	g := <-c
	clearParam(&g)
}

func ParamKinds(f paramFrame) int {
	if f.Kind == 1 {
		return 1
	}
	if f.Kind == 2 {
		return 2
	}
	return 0
}

type localFrame struct {
	Kind int
	T    string
}

// a variable that is in no container: no note that the elements of one are not told apart
func LocalF() {
	var f localFrame
	f.Kind = 1
	f.T = lib.Source()
	lib.Sink(f.T)
}

func LocalKinds(f localFrame) int {
	if f.Kind == 1 {
		return 1
	}
	if f.Kind == 2 {
		return 2
	}
	return 0
}

type numberFrame struct {
	Kind int
	N    int
	T    string
}

// A number is not narrowed by the branch: the value of the kind 1 is still read as a number in the arm of the kind 2, with a
// note, though not as a string. This is what is reported now, not a flow that is there.
func NumberMixed() {
	n, _ := strconv.Atoi(lib.Source())
	c := make(chan numberFrame, 2)
	c <- numberFrame{Kind: 1, N: n, T: lib.Source()}
	c <- numberFrame{Kind: 2, N: 3, T: "x"}
	f := <-c
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
		lib.Sink(strconv.Itoa(f.N))
	}
}

type severalFrame struct {
	Kind int
	T    string
}

// an arm of several kinds is not narrowed to one of them
func SeveralKindsF() {
	c := make(chan severalFrame, 1)
	c <- severalFrame{Kind: 1, T: lib.Source()}
	f := <-c
	switch f.Kind {
	case 1, 2:
		lib.Sink(f.T)
	}
}

type pushFrame struct {
	Kind int
	T    string
}

type pushQueue struct {
	in  []pushFrame
	pos int
}

func (q *pushQueue) push(f pushFrame) { q.in = append(q.in, f) }

func (q *pushQueue) read() pushFrame {
	f := q.in[q.pos]
	q.pos++
	return f
}

// put in by one method and taken out by another, the values of the two kinds stay apart
func PushReadC() {
	q := &pushQueue{}
	q.push(pushFrame{Kind: 1, T: lib.Source()})
	q.push(pushFrame{Kind: 2, T: "x"})
	f := q.read()
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// a kind that is a runtime value is read by every arm
func PushUnknownKindF(n int) {
	q := &pushQueue{}
	q.push(pushFrame{Kind: n, T: lib.Source()})
	f := q.read()
	if f.Kind == 2 {
		lib.Sink(f.T)
	}
}

type argFrame struct {
	Kind int
	T    string
}

func newArgFrame(k int, s string) argFrame { return argFrame{Kind: k, T: s} }

func passArgFrame(k int, s string) argFrame { return newArgFrame(k, s) }

func show1and2(f argFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// the kind is an argument of the constructor: each constant has its tag
func ArgKindC() {
	c := make(chan argFrame, 2)
	c <- newArgFrame(1, lib.Source())
	c <- newArgFrame(2, "x")
	show1and2(<-c)
}

func ArgKindF() {
	c := make(chan argFrame, 2)
	c <- newArgFrame(2, lib.Source())
	show1and2(<-c)
}

// the argument is passed on to the constructor
func PassedKindC() {
	c := make(chan argFrame, 2)
	c <- passArgFrame(1, lib.Source())
	show1and2(<-c)
}

// outside a branch the kind that an argument gave is read
func ArgKindOutsideF() {
	c := make(chan argFrame, 2)
	c <- newArgFrame(1, lib.Source())
	f := <-c
	lib.Sink(f.T)
}

// a constant that the field is compared with nowhere has no tag, as a read outside a branch would not know it
func ArgKindUncomparedF() {
	c := make(chan argFrame, 2)
	c <- newArgFrame(7, lib.Source())
	f := <-c
	lib.Sink(f.T)
}

func ArgKindRuntimeF(n int) {
	c := make(chan argFrame, 2)
	c <- newArgFrame(n, lib.Source())
	show1and2(<-c)
}

// Below, the values are appended to a slice and each is handed to a function that looks at its kind: the tag stays with
// the value where the constant index of the element does not.

type appendedOneCFrame struct {
	Kind int
	T    string
}

func handleAppendedOneC(f appendedOneCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended one by one: the arm of the kind 2 does not read the value of the kind 1
func AppendedOneC() {
	var q []appendedOneCFrame
	q = append(q, appendedOneCFrame{Kind: 1, T: lib.Source()})
	q = append(q, appendedOneCFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedOneC(f)
	}
}

type appendedOneFFrame struct {
	Kind int
	T    string
}

func handleAppendedOneF(f appendedOneFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended one by one: the arm of the kind 2 reads the value of the kind 2
func AppendedOneF() {
	var q []appendedOneFFrame
	q = append(q, appendedOneFFrame{Kind: 2, T: lib.Source()})
	q = append(q, appendedOneFFrame{Kind: 1, T: "k"})
	for _, f := range q {
		handleAppendedOneF(f)
	}
}

type appendedOneOutsideFFrame struct {
	Kind int
	T    string
}

func handleAppendedOneOutsideF(f appendedOneOutsideFFrame) {
	lib.Sink(f.T)
	switch f.Kind {
	case 1:
	case 2:
	}
}

// appended one by one: a read that does not look at the kind reads every kind
func AppendedOneOutsideF() {
	var q []appendedOneOutsideFFrame
	q = append(q, appendedOneOutsideFFrame{Kind: 1, T: lib.Source()})
	q = append(q, appendedOneOutsideFFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedOneOutsideF(f)
	}
}

type appendedOneUnknownKindFFrame struct {
	Kind int
	T    string
}

func handleAppendedOneUnknownKindF(f appendedOneUnknownKindFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended one by one: a kind that is not a constant is read by every arm
func AppendedOneUnknownKindF(k int) {
	var q []appendedOneUnknownKindFFrame
	q = append(q, appendedOneUnknownKindFFrame{Kind: k, T: lib.Source()})
	q = append(q, appendedOneUnknownKindFFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedOneUnknownKindF(f)
	}
}

type appendedTwoCFrame struct {
	Kind int
	T    string
}

func handleAppendedTwoC(f appendedTwoCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// two values appended at once: the arm of the kind 2 does not read the value of the kind 1
func AppendedTwoC() {
	var q []appendedTwoCFrame
	q = append(q, appendedTwoCFrame{Kind: 1, T: lib.Source()}, appendedTwoCFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedTwoC(f)
	}
}

type appendedTwoFFrame struct {
	Kind int
	T    string
}

func handleAppendedTwoF(f appendedTwoFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// two values appended at once: the arm of the kind 2 reads the value of the kind 2
func AppendedTwoF() {
	var q []appendedTwoFFrame
	q = append(q, appendedTwoFFrame{Kind: 2, T: lib.Source()}, appendedTwoFFrame{Kind: 1, T: "k"})
	for _, f := range q {
		handleAppendedTwoF(f)
	}
}

type appendedTwoOutsideFFrame struct {
	Kind int
	T    string
}

func handleAppendedTwoOutsideF(f appendedTwoOutsideFFrame) {
	lib.Sink(f.T)
	switch f.Kind {
	case 1:
	case 2:
	}
}

// two values appended at once: a read that does not look at the kind reads every kind
func AppendedTwoOutsideF() {
	var q []appendedTwoOutsideFFrame
	q = append(q, appendedTwoOutsideFFrame{Kind: 1, T: lib.Source()}, appendedTwoOutsideFFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedTwoOutsideF(f)
	}
}

type appendedTwoUnknownKindFFrame struct {
	Kind int
	T    string
}

func handleAppendedTwoUnknownKindF(f appendedTwoUnknownKindFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// two values appended at once: a kind that is not a constant is read by every arm
func AppendedTwoUnknownKindF(k int) {
	var q []appendedTwoUnknownKindFFrame
	q = append(q, appendedTwoUnknownKindFFrame{Kind: k, T: lib.Source()}, appendedTwoUnknownKindFFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedTwoUnknownKindF(f)
	}
}

type appendedMoreCFrame struct {
	Kind int
	T    string
}

func handleAppendedMoreC(f appendedMoreCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// the values of another slice appended: the arm of the kind 2 does not read the value of the kind 1
func AppendedMoreC() {
	var q []appendedMoreCFrame
	more := []appendedMoreCFrame{{Kind: 1, T: lib.Source()}, {Kind: 2, T: "k"}}
	q = append(q, more...)
	for _, f := range q {
		handleAppendedMoreC(f)
	}
}

type appendedMoreFFrame struct {
	Kind int
	T    string
}

func handleAppendedMoreF(f appendedMoreFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// the values of another slice appended: the arm of the kind 2 reads the value of the kind 2
func AppendedMoreF() {
	var q []appendedMoreFFrame
	more := []appendedMoreFFrame{{Kind: 2, T: lib.Source()}, {Kind: 1, T: "k"}}
	q = append(q, more...)
	for _, f := range q {
		handleAppendedMoreF(f)
	}
}

type appendedMoreOutsideFFrame struct {
	Kind int
	T    string
}

func handleAppendedMoreOutsideF(f appendedMoreOutsideFFrame) {
	lib.Sink(f.T)
	switch f.Kind {
	case 1:
	case 2:
	}
}

// the values of another slice appended: a read that does not look at the kind reads every kind
func AppendedMoreOutsideF() {
	var q []appendedMoreOutsideFFrame
	more := []appendedMoreOutsideFFrame{{Kind: 1, T: lib.Source()}, {Kind: 2, T: "k"}}
	q = append(q, more...)
	for _, f := range q {
		handleAppendedMoreOutsideF(f)
	}
}

type appendedMoreUnknownKindFFrame struct {
	Kind int
	T    string
}

func handleAppendedMoreUnknownKindF(f appendedMoreUnknownKindFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// the values of another slice appended: a kind that is not a constant is read by every arm
func AppendedMoreUnknownKindF(k int) {
	var q []appendedMoreUnknownKindFFrame
	more := []appendedMoreUnknownKindFFrame{{Kind: k, T: lib.Source()}, {Kind: 2, T: "k"}}
	q = append(q, more...)
	for _, f := range q {
		handleAppendedMoreUnknownKindF(f)
	}
}

type appendedLoopCFrame struct {
	Kind int
	T    string
}

func handleAppendedLoopC(f appendedLoopCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended in a loop: the arm of the kind 2 does not read the value of the kind 1
func AppendedLoopC() {
	var q []appendedLoopCFrame
	for range 2 {
		q = append(q, appendedLoopCFrame{Kind: 1, T: lib.Source()})
		q = append(q, appendedLoopCFrame{Kind: 2, T: "k"})
	}
	for _, f := range q {
		handleAppendedLoopC(f)
	}
}

type appendedLoopFFrame struct {
	Kind int
	T    string
}

func handleAppendedLoopF(f appendedLoopFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended in a loop: the arm of the kind 2 reads the value of the kind 2
func AppendedLoopF() {
	var q []appendedLoopFFrame
	for range 2 {
		q = append(q, appendedLoopFFrame{Kind: 2, T: lib.Source()})
		q = append(q, appendedLoopFFrame{Kind: 1, T: "k"})
	}
	for _, f := range q {
		handleAppendedLoopF(f)
	}
}

type appendedLoopOutsideFFrame struct {
	Kind int
	T    string
}

func handleAppendedLoopOutsideF(f appendedLoopOutsideFFrame) {
	lib.Sink(f.T)
	switch f.Kind {
	case 1:
	case 2:
	}
}

// appended in a loop: a read that does not look at the kind reads every kind
func AppendedLoopOutsideF() {
	var q []appendedLoopOutsideFFrame
	for range 2 {
		q = append(q, appendedLoopOutsideFFrame{Kind: 1, T: lib.Source()})
		q = append(q, appendedLoopOutsideFFrame{Kind: 2, T: "k"})
	}
	for _, f := range q {
		handleAppendedLoopOutsideF(f)
	}
}

type appendedLoopUnknownKindFFrame struct {
	Kind int
	T    string
}

func handleAppendedLoopUnknownKindF(f appendedLoopUnknownKindFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended in a loop: a kind that is not a constant is read by every arm
func AppendedLoopUnknownKindF(k int) {
	var q []appendedLoopUnknownKindFFrame
	for range 2 {
		q = append(q, appendedLoopUnknownKindFFrame{Kind: k, T: lib.Source()})
		q = append(q, appendedLoopUnknownKindFFrame{Kind: 2, T: "k"})
	}
	for _, f := range q {
		handleAppendedLoopUnknownKindF(f)
	}
}

type appendedMadeCFrame struct {
	Kind int
	T    string
}

func handleAppendedMadeC(f appendedMadeCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended to a slice of a length that is not known: the arm of the kind 2 does not read the value of the kind 1
func AppendedMadeC(n int) {
	q := make([]appendedMadeCFrame, n)
	q = append(q, appendedMadeCFrame{Kind: 1, T: lib.Source()})
	q = append(q, appendedMadeCFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedMadeC(f)
	}
}

type appendedMadeFFrame struct {
	Kind int
	T    string
}

func handleAppendedMadeF(f appendedMadeFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended to a slice of a length that is not known: the arm of the kind 2 reads the value of the kind 2
func AppendedMadeF(n int) {
	q := make([]appendedMadeFFrame, n)
	q = append(q, appendedMadeFFrame{Kind: 2, T: lib.Source()})
	q = append(q, appendedMadeFFrame{Kind: 1, T: "k"})
	for _, f := range q {
		handleAppendedMadeF(f)
	}
}

type appendedMadeOutsideFFrame struct {
	Kind int
	T    string
}

func handleAppendedMadeOutsideF(f appendedMadeOutsideFFrame) {
	lib.Sink(f.T)
	switch f.Kind {
	case 1:
	case 2:
	}
}

// appended to a slice of a length that is not known: a read that does not look at the kind reads every kind
func AppendedMadeOutsideF(n int) {
	q := make([]appendedMadeOutsideFFrame, n)
	q = append(q, appendedMadeOutsideFFrame{Kind: 1, T: lib.Source()})
	q = append(q, appendedMadeOutsideFFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedMadeOutsideF(f)
	}
}

type appendedMadeUnknownKindFFrame struct {
	Kind int
	T    string
}

func handleAppendedMadeUnknownKindF(f appendedMadeUnknownKindFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended to a slice of a length that is not known: a kind that is not a constant is read by every arm
func AppendedMadeUnknownKindF(n, k int) {
	q := make([]appendedMadeUnknownKindFFrame, n)
	q = append(q, appendedMadeUnknownKindFFrame{Kind: k, T: lib.Source()})
	q = append(q, appendedMadeUnknownKindFFrame{Kind: 2, T: "k"})
	for _, f := range q {
		handleAppendedMadeUnknownKindF(f)
	}
}

type appendedCutCFrame struct {
	Kind int
	T    string
}

func handleAppendedCutC(f appendedCutCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended and then cut from a low bound that is not known: the arm of the kind 2 does not read the value of the kind 1
func AppendedCutC(n int) {
	var q []appendedCutCFrame
	q = append(q, appendedCutCFrame{Kind: 1, T: lib.Source()}, appendedCutCFrame{Kind: 2, T: "k"})
	q = q[n:]
	for _, f := range q {
		handleAppendedCutC(f)
	}
}

type appendedCutFFrame struct {
	Kind int
	T    string
}

func handleAppendedCutF(f appendedCutFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended and then cut from a low bound that is not known: the arm of the kind 2 reads the value of the kind 2
func AppendedCutF(n int) {
	var q []appendedCutFFrame
	q = append(q, appendedCutFFrame{Kind: 2, T: lib.Source()}, appendedCutFFrame{Kind: 1, T: "k"})
	q = q[n:]
	for _, f := range q {
		handleAppendedCutF(f)
	}
}

type appendedCutOutsideFFrame struct {
	Kind int
	T    string
}

func handleAppendedCutOutsideF(f appendedCutOutsideFFrame) {
	lib.Sink(f.T)
	switch f.Kind {
	case 1:
	case 2:
	}
}

// appended and then cut from a low bound that is not known: a read that does not look at the kind reads every kind
func AppendedCutOutsideF(n int) {
	var q []appendedCutOutsideFFrame
	q = append(q, appendedCutOutsideFFrame{Kind: 1, T: lib.Source()}, appendedCutOutsideFFrame{Kind: 2, T: "k"})
	q = q[n:]
	for _, f := range q {
		handleAppendedCutOutsideF(f)
	}
}

type appendedCutUnknownKindFFrame struct {
	Kind int
	T    string
}

func handleAppendedCutUnknownKindF(f appendedCutUnknownKindFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended and then cut from a low bound that is not known: a kind that is not a constant is read by every arm
func AppendedCutUnknownKindF(n, k int) {
	var q []appendedCutUnknownKindFFrame
	q = append(q, appendedCutUnknownKindFFrame{Kind: k, T: lib.Source()}, appendedCutUnknownKindFFrame{Kind: 2, T: "k"})
	q = q[n:]
	for _, f := range q {
		handleAppendedCutUnknownKindF(f)
	}
}

// Below, the value lies two fields deep: its tag is no step of the depth a path is cut at, so the fields of one kind stay apart.

type deepSliceCFrame struct {
	Kind int
	T, U string
}

type deepSliceCConn struct{ q []deepSliceCFrame }

type deepSliceCServer struct{ c deepSliceCConn }

func handleDeepSliceC(f deepSliceCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.U)
	}
}

// appended to a slice two fields deep: another field of the same kind is not read
func DeepSliceC() {
	var s deepSliceCServer
	s.c.q = append(s.c.q, deepSliceCFrame{Kind: 2, T: lib.Source(), U: "ls"}, deepSliceCFrame{Kind: 1, T: "k", U: "ls"})
	for _, f := range s.c.q {
		handleDeepSliceC(f)
	}
}

type deepSliceFFrame struct {
	Kind int
	T, U string
}

type deepSliceFConn struct{ q []deepSliceFFrame }

type deepSliceFServer struct{ c deepSliceFConn }

func handleDeepSliceF(f deepSliceFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// appended to a slice two fields deep: the field that holds the value is read
func DeepSliceF() {
	var s deepSliceFServer
	s.c.q = append(s.c.q, deepSliceFFrame{Kind: 2, T: lib.Source(), U: "ls"}, deepSliceFFrame{Kind: 1, T: "k", U: "ls"})
	for _, f := range s.c.q {
		handleDeepSliceF(f)
	}
}

type deepFieldCFrame struct {
	Kind int
	T, U string
}

type deepFieldCConn struct{ f deepFieldCFrame }

type deepFieldCServer struct{ c deepFieldCConn }

func handleDeepFieldC(f deepFieldCFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.U)
	}
}

// held two fields deep, with no element on the way: another field of the same kind is not read
func DeepFieldC() {
	var s deepFieldCServer
	s.c.f = deepFieldCFrame{Kind: 2, T: lib.Source(), U: "ls"}
	handleDeepFieldC(s.c.f)
}

type deepFieldFFrame struct {
	Kind int
	T, U string
}

type deepFieldFConn struct{ f deepFieldFFrame }

type deepFieldFServer struct{ c deepFieldFConn }

func handleDeepFieldF(f deepFieldFFrame) {
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

// held two fields deep, with no element on the way: the field that holds the value is read
func DeepFieldF() {
	var s deepFieldFServer
	s.c.f = deepFieldFFrame{Kind: 2, T: lib.Source(), U: "ls"}
	handleDeepFieldF(s.c.f)
}
