package rowresponse

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"strings"

	"example.com/cases/lib"
)

// The writers of rows.yaml write to what they wrap. Where that is, or may be, a response, the write has a note: it is no
// finding. A line ending in "noted" has one; no other line has.

func direct(w http.ResponseWriter) {
	x := bufio.NewWriter(w)
	x.WriteString(lib.Source()) // noted
}

func encoder(w http.ResponseWriter) {
	json.NewEncoder(w).Encode(lib.Source()) // noted
}

func records(w http.ResponseWriter) {
	csv.NewWriter(w).Write([]string{lib.Source()}) // noted
}

func compressed(w http.ResponseWriter) {
	gzip.NewWriter(w).Write([]byte(lib.Source())) // noted
}

// the call is a sink of its own, which says it
func multi(w http.ResponseWriter) {
	x := io.MultiWriter(w, io.Discard)
	x.Write([]byte(lib.Source())) // noted
}

// the row of the user takes the sink of the built-in row away
func writeTo(w http.ResponseWriter) {
	var b bytes.Buffer
	b.WriteString(lib.Source())
	b.WriteTo(w) // noted
}

func branch(w http.ResponseWriter, c bool) {
	var b bytes.Buffer
	x := bufio.NewWriter(&b)
	if c {
		x = bufio.NewWriter(w)
	}
	x.WriteString(lib.Source()) // noted
}

type recorder struct{ http.ResponseWriter }

func wrapped(w http.ResponseWriter) {
	x := bufio.NewWriter(&recorder{w})
	x.WriteString(lib.Source()) // noted
}

type holder struct{ out io.Writer }

func (h *holder) field() {
	x := bufio.NewWriter(h.out)
	x.WriteString(lib.Source()) // noted
}

func send(o io.Writer, v string) {
	x := bufio.NewWriter(o)
	x.WriteString(v) // noted
}

func relay(o io.Writer, v string) { send(o, v) }

func throughHelpers(w http.ResponseWriter) { relay(w, lib.Source()) }

func put(x *bufio.Writer, v string) {
	x.WriteString(v) // noted
}

func givenWriter(w http.ResponseWriter) { put(bufio.NewWriter(w), lib.Source()) }

func sendBuffer(o io.Writer, v string) {
	x := bufio.NewWriter(o)
	x.WriteString(v)
}

func toBuffer() {
	var b bytes.Buffer
	sendBuffer(&b, lib.Source())
}

func putBuffer(x *bufio.Writer, v string) {
	x.WriteString(v)
}

func givenBuffer() {
	var b bytes.Buffer
	putBuffer(bufio.NewWriter(&b), lib.Source())
}

func buffer() {
	var b bytes.Buffer
	x := bufio.NewWriter(&b)
	x.WriteString(lib.Source())
}

func constant(w http.ResponseWriter) {
	x := bufio.NewWriter(w)
	x.WriteString("ok")
}

func checked(w http.ResponseWriter) {
	x := bufio.NewWriter(w)
	x.WriteString(strings.TrimSpace(lib.Source()))
}

func elsewhere() {
	bufio.NewWriter(os.Stderr).WriteString(lib.Source())
}

func callsField(w http.ResponseWriter) { (&holder{w}).field() }

// a value of a type that is no interface, which no row with alias made, is not a response
func heldWriter(s *struct{ w *bufio.Writer }) {
	s.w.WriteString(lib.Source())
}

func callsHeld() { heldWriter(&struct{ w *bufio.Writer }{}) }

// The calls of the built-in rows that have a sink for a response: what that sink cannot see is what a row with alias
// wraps, here or in a caller.

func printed(w http.ResponseWriter) {
	fmt.Fprint(bufio.NewWriter(w), lib.Source()) // noted
}

func printTo(x *bufio.Writer, v string) {
	fmt.Fprint(x, v) // noted
}

func givenPrinted(w http.ResponseWriter) { printTo(bufio.NewWriter(w), lib.Source()) }

func printedBranch(w http.ResponseWriter, c bool) {
	var b bytes.Buffer
	x := bufio.NewWriter(&b)
	if c {
		x = bufio.NewWriter(w)
	}
	fmt.Fprint(x, lib.Source()) // noted
}

// the sink of the call has decided these: a Content-Type that a response does not run, and a type that no response is

func asJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, lib.Source())
}

func hashed(h hash.Hash) {
	h.Write([]byte(lib.Source()))
}

func callsHashed() { hashed(nil) }
