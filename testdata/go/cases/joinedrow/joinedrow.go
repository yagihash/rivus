// Writes through a writer that a branch chooses among what a row with alias returned: what is written is not taken to
// what the row was given, so each has a note (`// @note`). A branch among pointers has the finding (`// @found`, on the
// line of the source) and no note.
package joinedrow

import (
	"bufio"
	"bytes"
	"io"

	"example.com/cases/lib"
)

func Written(c bool) {
	var a, b bytes.Buffer
	w := io.MultiWriter(&b)
	if c {
		w = io.MultiWriter(&a)
	}
	w.Write([]byte(lib.Source())) // @note
	lib.Sink(b.String())
}

func Wrapped(c bool, o io.Writer) {
	w := io.MultiWriter(o)
	if c {
		w = io.MultiWriter(o, o)
	}
	bufio.NewWriter(w).WriteString(lib.Source()) // @note
}

func One() {
	var b bytes.Buffer
	w := io.MultiWriter(&b)
	bufio.NewWriter(w).WriteString(lib.Source()) // @found
	lib.Sink(b.String())
}

func Pointers(c bool) {
	var a, b bytes.Buffer
	var w io.Writer = &a
	if c {
		w = &b
	}
	bufio.NewWriter(w).WriteString(lib.Source()) // @found
	lib.Sink(b.String())
}
