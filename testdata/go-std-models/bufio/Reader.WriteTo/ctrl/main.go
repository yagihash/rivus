package main

import (
	"bufio"
	"bytes"
	"strings"

	"rivuslab/lab"
)

// The reader reads a constant.
func main() {
	var w bytes.Buffer
	_, _ = bufio.NewReader(strings.NewReader("bob")).WriteTo(&w)
	lab.Sink(w.String())
}
