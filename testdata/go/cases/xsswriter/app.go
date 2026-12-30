package xsswriter

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// A response written through an io.Writer (cmd/rivus/go_xss_writer_test.go). A function whose name ends in F has an xss
// finding, one that ends in N has no finding and a note that the writer may be a response, one that ends in Q has neither.

// --- made of a response in the function

func variableF(w http.ResponseWriter, r *http.Request) {
	var c io.Writer = w
	fmt.Fprint(c, r.FormValue("x"))
}

func conversionF(w http.ResponseWriter, r *http.Request) {
	c := io.Writer(w)
	fmt.Fprintf(c, "%s", r.FormValue("x"))
}

func mergeF(w http.ResponseWriter, r *http.Request) {
	s := r.FormValue("x")
	var c io.Writer = w
	if s != "" {
		c = io.Discard
	}
	fmt.Fprintln(c, s)
}

func writeStringF(w http.ResponseWriter, r *http.Request) {
	var c io.Writer = w
	io.WriteString(c, r.FormValue("x"))
}

func writeMethodF(w http.ResponseWriter, r *http.Request) {
	var c io.Writer = w
	c.Write([]byte(r.FormValue("x")))
}

type A interface{ io.Writer }
type B interface{ io.Writer }
type C interface{ io.Writer }

func manyConversionsF(w http.ResponseWriter, r *http.Request) {
	var a A = w
	var b B = a
	var c C = b
	var d any = c
	var e any = d
	fmt.Fprint(io.Writer(e.(C)), r.FormValue("x"))
}

func capturedF(w http.ResponseWriter, r *http.Request) {
	var c io.Writer = w
	func() { fmt.Fprint(c, "hello") }()
	fmt.Fprint(c, r.FormValue("x"))
}

// --- made elsewhere: a parameter, decided by each caller

// write is given a response by parameterQ and a file by it too: the finding is for the response only.
func write(o io.Writer, s string) { fmt.Fprint(o, s) } // F

func parameterQ(w http.ResponseWriter, r *http.Request) {
	write(w, r.FormValue("x"))
	write(os.Stderr, r.FormValue("y"))
}

func twiceQ(w http.ResponseWriter, r *http.Request) { outer(w, r.FormValue("x")) }

func outer(o io.Writer, s string) { inner(o, s) }

func inner(o io.Writer, s string) { fmt.Fprintln(o, s) } // F

func toFile(o io.Writer, s string) { fmt.Fprint(o, s) } // Q: every caller gives a file

func toFileOut(o io.Writer, s string) { toFile(o, s) }

func toFileQ(w http.ResponseWriter, r *http.Request) {
	toFile(os.Stderr, r.FormValue("x"))
	var buf bytes.Buffer
	toFileOut(&buf, r.FormValue("x"))
	var sb strings.Builder
	toFileOut(&sb, r.FormValue("x"))
}

func toJSON(o io.Writer, s string) { fmt.Fprint(o, s) } // Q: the response is JSON

func toJSONQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	toJSON(w, r.FormValue("x"))
	toJSON(w, r.FormValue("y"))
}

type holder struct{ w io.Writer }

// fromField is given a value that nothing shows: the caller says nothing about it.
func fromField(o io.Writer, s string) { fmt.Fprint(o, s) } // N

// holder.w is stored in two places, so that h.w is not decided.
func fromFieldQ(w http.ResponseWriter, r *http.Request, h *holder) {
	h2 := &holder{w: w}
	h2.w = os.Stderr
	fromField(h.w, r.FormValue("x"))
}

// --- a wrapper of the response that the type does not show: the write may reach it, so the note stays

type recorder struct {
	http.ResponseWriter
	n int
}

func viaRecorder(o io.Writer, s string) { fmt.Fprint(o, s) } // N

func recorderQ(w http.ResponseWriter, r *http.Request) {
	viaRecorder(&recorder{ResponseWriter: w}, r.FormValue("x"))
}

func viaBuffered(o io.Writer, s string) { fmt.Fprint(o, s) } // N

func bufferedQ(w http.ResponseWriter, r *http.Request) {
	bw := bufio.NewWriter(w)
	viaBuffered(bw, r.FormValue("x"))
	bw.Flush()
}

// --- one sink that two parameters decide: a response given for either of them is enough, and a caller that gives none
// (named neither...) is not a source of a finding

func mergedFirst(o, p io.Writer, s string, first bool) { // F
	c := p
	if first {
		c = o
	}
	fmt.Fprint(c, s)
}

func mergedSecond(o, p io.Writer, s string, first bool) { // F
	c := p
	if first {
		c = o
	}
	fmt.Fprint(c, s)
}

func mergedNone(o, p io.Writer, s string, first bool) { // Q
	c := p
	if first {
		c = o
	}
	fmt.Fprint(c, s)
}

func bothFirst(o, p io.Writer, s string) { // F
	fmt.Fprint(o, s)
	fmt.Fprint(p, s)
}

func bothSecond(o, p io.Writer, s string) { // F
	fmt.Fprint(o, s)
	fmt.Fprint(p, s)
}

func bothNone(o, p io.Writer, s string) { // Q
	fmt.Fprint(o, s)
	fmt.Fprint(p, s)
}

func firstQ(w http.ResponseWriter, r *http.Request) {
	mergedFirst(w, os.Stderr, r.FormValue("x"), true)
	bothFirst(w, os.Stderr, r.FormValue("x"))
}

func secondQ(w http.ResponseWriter, r *http.Request) {
	mergedSecond(os.Stderr, w, r.FormValue("x"), false)
	bothSecond(os.Stderr, w, r.FormValue("x"))
}

func neitherQ(w http.ResponseWriter, r *http.Request) {
	s := r.FormValue("x")
	mergedFirst(os.Stderr, os.Stdout, s, true)
	mergedSecond(os.Stderr, os.Stdout, s, true)
	mergedNone(os.Stderr, os.Stdout, s, true)
	bothFirst(os.Stderr, os.Stdout, s)
	bothSecond(os.Stderr, os.Stdout, s)
	bothNone(os.Stderr, os.Stdout, s)
}

// --- made elsewhere: a field. It is a response where the program stores into it in one place, and that is one

type page struct{ out io.Writer }

func (p *page) lineF(s string) { fmt.Fprintln(p.out, s) } // F

func methodQ(w http.ResponseWriter, r *http.Request) {
	p := &page{out: w}
	p.lineF(r.FormValue("x"))
}

type shared struct{ out io.Writer }

func (p shared) printN(s string) { fmt.Fprint(p.out, s) } // N: stored in two places

func sharedQ(w http.ResponseWriter, r *http.Request) {
	p := shared{out: w}
	p.printN(r.FormValue("x"))
	q := shared{out: os.Stderr}
	q.printN(r.FormValue("y"))
}

type report struct{ out io.Writer }

func fieldF(w http.ResponseWriter, r *http.Request) {
	p := report{out: w}
	fmt.Fprint(p.out, r.FormValue("x"))
}

func assertedF(o any, s string) {
	if out, ok := o.(io.Writer); ok {
		fmt.Fprint(out, s)
	}
}

func anyQ(w http.ResponseWriter, r *http.Request) {
	assertedF(w, r.FormValue("x"))
}

// --- not a response

func otherWritersQ(w http.ResponseWriter, r *http.Request) {
	var c io.Writer = os.Stderr
	fmt.Fprint(c, r.FormValue("x"))
	var buf bytes.Buffer
	var c2 io.Writer = &buf
	fmt.Fprint(c2, r.FormValue("x"))
	io.WriteString(c2, r.FormValue("x"))
	c2.Write([]byte(r.FormValue("x")))
	h := sha256.New()
	fmt.Fprint(h, r.FormValue("x"))
}

func reassignedQ(w http.ResponseWriter, r *http.Request) {
	var c io.Writer = w
	fmt.Fprint(c, "hello")
	c = os.Stderr
	fmt.Fprint(c, r.FormValue("x"))
}

// --- a response that is not a place for xss: its Content-Type is set before the write

func jsonFprintQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	fmt.Fprint(c, r.FormValue("x"))
}

func jsonWriteQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	c.Write([]byte(r.FormValue("x")))
}

func jsonMergeQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	if r.Method == "" {
		c = io.Discard
	}
	fmt.Fprint(c, r.FormValue("x"))
}

func jsonCapturedQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	func() { fmt.Fprint(c, "hello") }()
	fmt.Fprint(c, r.FormValue("x"))
}

func jsonInClosureN(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	x := r.FormValue("x")
	func() { fmt.Fprint(c, x) }()
}

func jsonBothQ(w, w2 http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w2.Header().Set("Content-Type", "text/plain")
	var c io.Writer = w
	if r.Method == "" {
		c = w2
	}
	fmt.Fprint(c, r.FormValue("x"))
}

func htmlMergeF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	var c io.Writer = w
	if r.Method == "" {
		c = io.Discard
	}
	fmt.Fprint(c, r.FormValue("x"))
}

func lateSetMergeF(w http.ResponseWriter, r *http.Request) {
	var c io.Writer = w
	if r.Method == "" {
		c = io.Discard
	}
	fmt.Fprint(c, r.FormValue("x"))
	w.Header().Set("Content-Type", "application/json")
}

func otherSetMergeF(w, w2 http.ResponseWriter, r *http.Request) {
	w2.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	if r.Method == "" {
		c = io.Discard
	}
	fmt.Fprint(c, r.FormValue("x"))
}

func oneSetOfTwoF(w, w2 http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	if r.Method == "" {
		c = w2
	}
	fmt.Fprint(c, r.FormValue("x"))
}

func closureSetsF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	func() { c = os.Stderr }()
	fmt.Fprint(c, "hello")
	func() { c.(http.ResponseWriter).Header().Set("Content-Type", "text/html") }()
	fmt.Fprint(c, r.FormValue("x"))
}

// M: a finding with a note that the writer may be another value than the response that has the Set.
func orParameterM(w http.ResponseWriter, r *http.Request, o io.Writer) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	if r.Method == "" {
		c = o
	}
	fmt.Fprint(c, r.FormValue("x"))
}

func assertedQ(w http.ResponseWriter, r *http.Request, o any) {
	rw := o.(http.ResponseWriter)
	rw.Header().Set("Content-Type", "application/json")
	fmt.Fprint(rw, r.FormValue("x"))
}

type concrete struct{ http.ResponseWriter }

func boxedAgainF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	if k, ok := w.(*concrete); ok {
		var d http.ResponseWriter = k
		d.Header().Set("Content-Type", "text/html")
	}
	fmt.Fprint(c, r.FormValue("x"))
}

var addressed io.Writer

func setAddressed(w io.Writer) {
	p := &addressed
	*p = w
}

// M: the variable is assigned through its address.
func addressedGlobalM(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	if r.Method == "" {
		c = addressed
	}
	fmt.Fprint(c, r.FormValue("x"))
}

func assertedWriterQ(w http.ResponseWriter, r *http.Request, o io.Writer) {
	rw, ok := o.(http.ResponseWriter)
	if !ok {
		return
	}
	rw.Header().Set("Content-Type", "application/json")
	var c io.Writer = rw
	c.Write([]byte(r.FormValue("x")))
}

// A chain of assertions of the same variable: each is followed once, or the work doubles with each.
func assertedChainQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c io.Writer = w
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	if x, ok := c.(http.ResponseWriter); ok {
		c = x
	}
	fmt.Fprint(c, r.FormValue("x"))
}

// --- the write is a method of the writer itself: the condition is on the receiver, and each caller decides it too

func rawWrite(o io.Writer, s string) { o.Write([]byte(s)) } // F

func rawParameterQ(w http.ResponseWriter, r *http.Request) {
	rawWrite(w, r.FormValue("x"))
	rawWrite(os.Stderr, r.FormValue("y"))
}

func rawOuter(o io.Writer, s string) { rawInner(o, s) }

func rawInner(o io.Writer, s string) { o.Write([]byte(s)) } // F

func rawTwiceQ(w http.ResponseWriter, r *http.Request) { rawOuter(w, r.FormValue("x")) }

func rawToFile(o io.Writer, s string) { o.Write([]byte(s)) } // Q: every caller gives a file or a constant

func rawToFileQ(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	rawToFile(&buf, r.FormValue("x"))
	rawToFile(os.Stderr, r.FormValue("x"))
	rawToFile(w, "constant")
}

func rawJSON(o io.Writer, s string) { o.Write([]byte(s)) } // Q: the response is text/plain

func rawJSONQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	rawJSON(w, r.FormValue("x"))
}

func rawField(o io.Writer, s string) { o.Write([]byte(s)) } // N

func rawFieldQ(w http.ResponseWriter, r *http.Request, h *holder) {
	rawField(h.w, r.FormValue("x"))
}

// the response is text/css: no xss, and the css_injection that the caller's header turns on
func rawCSS(o io.Writer, s string) { o.Write([]byte(s)) }

func rawCSSQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	rawCSS(w, r.FormValue("x"))
}
