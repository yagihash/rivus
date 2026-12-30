package aliasrow

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"

	"example.com/cases/lib"
)

// A writer of an object that is made here, kept where a write through it is not followed: a line ending in "kept" has the
// note. What is read by no other name has none, and neither has what a write is followed through.

var (
	globalBuffer bytes.Buffer
	globalWriter = bufio.NewWriter(&globalBuffer) // kept
)

func returnedBeside() (*bufio.Writer, *bytes.Buffer) {
	b := &bytes.Buffer{}
	return bufio.NewWriter(b), b // kept
}

func multiReturnedBeside() (io.Writer, *bytes.Buffer) {
	b := &bytes.Buffer{}
	return io.MultiWriter(b), b // kept
}

type pair struct {
	b *bytes.Buffer
	w *bufio.Writer
}

func inReturnedStruct() *pair {
	b := &bytes.Buffer{}
	return &pair{b, bufio.NewWriter(b)} // kept
}

func inParameter(p *pair) {
	p.b = &bytes.Buffer{}
	p.w = bufio.NewWriter(p.b) // kept
}

func sent() {
	b := &bytes.Buffer{}
	c := make(chan *bufio.Writer, 1)
	c <- bufio.NewWriter(b)         // kept
	(<-c).WriteString(lib.Source()) // @source(sent)
	lib.Sink(b.String())            // @sink(sent)
}

func selected(c chan *bufio.Writer) {
	b := &bytes.Buffer{}
	select {
	case c <- bufio.NewWriter(b): // kept
	default:
	}
	lib.Sink(b.String())
}

func methodValue() {
	b := &bytes.Buffer{}
	f := bufio.NewWriter(b).WriteString // kept
	f(lib.Source())
	lib.Sink(b.String())
}

type funcs struct {
	f func(string) (int, error)
	b *bytes.Buffer
}

func inFunctionField() *funcs {
	b := &bytes.Buffer{}
	return &funcs{bufio.NewWriter(b).WriteString, b} // kept
}

func inReturnedClosure() (func(string), *bytes.Buffer) {
	b := &bytes.Buffer{}
	x := bufio.NewWriter(b) // kept
	return func(v string) { x.WriteString(v) }, b
}

// a captured writer is noted also where the closure is only called here, and the write is followed
func inCalledClosure() {
	b := &bytes.Buffer{}
	x := bufio.NewWriter(b) // kept
	f := func() {
		x.WriteString(lib.Source()) // @source(inCalledClosure)
	}
	f()
	lib.Sink(b.String()) // @sink(inCalledClosure)
}

func inReturnedMap() (map[string]*bufio.Writer, *bytes.Buffer) {
	b := &bytes.Buffer{}
	m := map[string]*bufio.Writer{}
	m["a"] = bufio.NewWriter(b) // kept
	return m, b
}

func appendedAndReturned(ws []*bufio.Writer) ([]*bufio.Writer, *bytes.Buffer) {
	b := &bytes.Buffer{}
	return append(ws, bufio.NewWriter(b)), b // kept
}

func inAnyVariable() {
	b := &bytes.Buffer{}
	anyWriter = bufio.NewWriter(b) // kept
	lib.Sink(b.String())
}

var anyWriter any

func thrown() {
	b := &bytes.Buffer{}
	defer func() { lib.Sink(b.String()) }()
	panic(bufio.NewWriter(b)) // kept
}

// a package variable that is wrapped here and kept
func wrappingGlobal() {
	kept = bufio.NewWriter(&globalBuffer) // kept
}

// read by no other name: what is made only to be wrapped, and what is not of this program
func madeOnlyToBeWrapped() *bufio.Writer { return bufio.NewWriter(&bytes.Buffer{}) }

func declaredOnlyToBeWrapped() *bufio.Writer {
	var b bytes.Buffer
	return bufio.NewWriter(&b)
}

func external() {
	kept = bufio.NewWriter(os.Stdout)
}

// kept in what stays here: the write is followed
func inLocalMap() {
	b := &bytes.Buffer{}
	m := map[string]*bufio.Writer{}
	m["a"] = bufio.NewWriter(b)
	m["a"].WriteString(lib.Source()) // @source(inLocalMap)
	lib.Sink(b.String())             // @sink(inLocalMap)
}

func inLocalSlice() {
	b := &bytes.Buffer{}
	ws := []*bufio.Writer{bufio.NewWriter(b)}
	ws[0].WriteString(lib.Source()) // @source(inLocalSlice)
	lib.Sink(b.String())            // @sink(inLocalSlice)
}

func inLocalAppend() {
	b := &bytes.Buffer{}
	var ws []*bufio.Writer
	ws = append(ws, bufio.NewWriter(b))
	ws[0].WriteString(lib.Source()) // @source(inLocalAppend)
	lib.Sink(b.String())            // @sink(inLocalAppend)
}

func inLocalStruct() {
	b := &bytes.Buffer{}
	var p pair
	p.w = bufio.NewWriter(b)
	p.w.WriteString(lib.Source()) // @source(inLocalStruct)
	lib.Sink(b.String())          // @sink(inLocalStruct)
}

func writeTo(x *bufio.Writer, v string) { x.WriteString(v) }

func givenToGo() {
	b := &bytes.Buffer{}
	go writeTo(bufio.NewWriter(b), lib.Source()) // @source(givenToGo)
	lib.Sink(b.String())                         // @sink(givenToGo)
}

func givenToDefer() {
	b := &bytes.Buffer{}
	defer func() { lib.Sink(b.String()) }()         // @sink(givenToDefer)
	defer writeTo(bufio.NewWriter(b), lib.Source()) // @source(givenToDefer)
}

// what is given to a call whole may be kept there, or written through: the struct that holds the writer is not the writer
func givenWhole() {
	var p pair
	p.b = &bytes.Buffer{}
	p.w = bufio.NewWriter(p.b) // kept
	takePair(p)
}

func copiedAndGiven(q *pair) {
	var p pair
	b := &bytes.Buffer{}
	p.w = bufio.NewWriter(b) // kept
	*q = pair{}
	takePair(p)
	lib.Sink(b.String())
}

var taken *bufio.Writer

func takePair(p pair) { taken = p.w }

// the writer read out of what stays here may be given to a call, also as an interface
func readAndGiven() {
	b := &bytes.Buffer{}
	m := map[string]*bufio.Writer{}
	m["a"] = bufio.NewWriter(b)
	io.WriteString(m["a"], lib.Source()) // @source(readAndGiven)
	lib.Sink(b.String())                 // @sink(readAndGiven)
}

type counter struct{ n int }

func (c *counter) Write(p []byte) (int, error) { c.n += len(p); return len(p), nil }

// filling in an object is not reading it
func initialisedToBeWrapped(n int) *bufio.Writer { return bufio.NewWriter(&counter{n: n}) }

// a variable of another program that is used twice is still not of this program
func externalUsedTwice() *bufio.Writer {
	var o io.Writer = os.Stdout
	fmt.Fprintln(o, "x")
	return bufio.NewWriter(o)
}

func convertedUsedTwice() (*bufio.Writer, io.Writer) {
	var o io.Writer = &bytes.Buffer{}
	return bufio.NewWriter(o), o // kept
}

// copy keeps what it is given, as append does
func copied(dst []*bufio.Writer) {
	b := &bytes.Buffer{}
	copy(dst, []*bufio.Writer{bufio.NewWriter(b)}) // kept
	lib.Sink(b.String())
}

func copiedFromVariable(dst []*bufio.Writer) {
	b := &bytes.Buffer{}
	ws := []*bufio.Writer{bufio.NewWriter(b)} // kept
	copy(dst, ws)
	lib.Sink(b.String())
}
