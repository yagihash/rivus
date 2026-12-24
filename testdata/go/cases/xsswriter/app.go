package xsswriter

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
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

// --- made elsewhere: a parameter, a field

func write(o io.Writer, s string) { fmt.Fprint(o, s) } // N

func parameterQ(w http.ResponseWriter, r *http.Request) {
	write(w, r.FormValue("x"))
	write(os.Stderr, r.FormValue("y"))
}

type page struct{ out io.Writer }

func (p *page) lineN(s string) { fmt.Fprintln(p.out, s) }

func methodQ(w http.ResponseWriter, r *http.Request) {
	p := &page{out: w}
	p.lineN(r.FormValue("x"))
}

func fieldN(w http.ResponseWriter, r *http.Request) {
	p := page{out: w}
	fmt.Fprint(p.out, r.FormValue("x"))
}

func assertedN(o any, s string) {
	if out, ok := o.(io.Writer); ok {
		fmt.Fprint(out, s)
	}
}

func anyQ(w http.ResponseWriter, r *http.Request) {
	assertedN(w, r.FormValue("x"))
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
