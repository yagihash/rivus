// Package writer_to is a cell of the zoo.
//
// @cell(F/conv/writer-to)
// @shape: the value goes through buffers by WriteTo, io.CopyN and io.CopyBuffer, and the last buffer is the sink (rules for them)
package writer_to

import (
	"bytes"
	"io"
	"strings"

	"zoo/mark"
)

func init() {
	mark.Case("F/conv/writer-to/vuln", vuln)
	mark.Case("F/conv/writer-to/fixed", fixed)
	mark.Case("F/conv/writer-to/decoy", decoy)
}

// copied returns s after it went through each of the writers.
func copied(s string) string {
	var a, b, c, d, e bytes.Buffer
	_, _ = strings.NewReader(s).WriteTo(&a)
	_, _ = a.WriteTo(&b)
	_, _ = bytes.NewReader(b.Bytes()).WriteTo(&c)
	_, _ = io.CopyN(&d, &c, int64(c.Len()))
	_, _ = io.CopyBuffer(&e, &d, nil)
	return e.String()
}

func vuln() { // @vuln
	mark.SinkCmd(copied(mark.Src("conv-writer-to-vuln"))) // @source(conv-writer-to-vuln) @sink(conv-writer-to-vuln)
}

func fixed() { // @fixed
	mark.SinkCmd(copied(mark.CleanCmd(mark.Src("conv-writer-to-fixed")))) // @sink(none)
}

func decoy() { // @decoy
	var a, b bytes.Buffer
	_, _ = strings.NewReader(mark.Src("conv-writer-to-decoy")).WriteTo(&a) // @source(conv-writer-to-decoy)
	_, _ = strings.NewReader("constant").WriteTo(&b)
	mark.SinkCmd(b.String()) // @sink(none) @nosink(conv-writer-to-decoy)
	mark.SinkSQL(a.String()) // @sink(conv-writer-to-decoy)
}
