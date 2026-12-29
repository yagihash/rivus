package main

import (
	"bufio"
	"bytes"
	"strings"

	"rivuslab/lab"
)

// The value is written into w, and other is what is used.
func main() {
	var w, other bytes.Buffer
	_, _ = bufio.NewReader(strings.NewReader(lab.Source())).WriteTo(&w)
	lab.Sink(other.String())
}
