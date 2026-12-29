package main

import (
	"bytes"
	"strings"

	"rivuslab/lab"
)

// The reader reads a constant.
func main() {
	var b bytes.Buffer
	_, _ = b.ReadFrom(strings.NewReader("bob"))
	lab.Sink(b.String())
}
