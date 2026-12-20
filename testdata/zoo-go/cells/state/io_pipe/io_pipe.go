// Package io_pipe is a cell of the zoo.
//
// @cell(F/state/io-pipe)
// @shape: what the writer end of an io.Pipe is given is what the reader end reads
package io_pipe

import (
	"io"

	"zoo/mark"
)

func init() {
	mark.Case("F/state/io-pipe/vuln", vuln)
	mark.Case("F/state/io-pipe/fixed", fixed)
	mark.Case("F/state/io-pipe/decoy", decoy)
}

// pipeOf writes s to the writer end of a new pipe and gives the reader end.
func pipeOf(s string) *io.PipeReader {
	r, w := io.Pipe()
	go func() {
		_, _ = w.Write([]byte(s))
		_ = w.Close()
	}()
	return r
}

func vuln() { // @vuln
	r, w := io.Pipe()
	s := mark.Src("state-io-pipe-vuln") // @source(state-io-pipe-vuln)
	go func() {
		_, _ = w.Write([]byte(s))
		_ = w.Close()
	}()
	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	mark.SinkCmd(string(buf[:n])) // @sink(state-io-pipe-vuln)
}

func fixed() { // @fixed
	r := pipeOf(mark.CleanCmd(mark.Src("state-io-pipe-fixed")))
	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	mark.SinkCmd(string(buf[:n])) // @sink(none)
}

func decoy() { // @decoy
	t := mark.Src("state-io-pipe-decoy") // @source(state-io-pipe-decoy)
	r := pipeOf("constant")
	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	mark.SinkCmd(string(buf[:n])) // @sink(none) @nosink(state-io-pipe-decoy)
	mark.SinkSQL(t)               // @sink(state-io-pipe-decoy)
}
