package main

import (
	"bytes"
	"strings"

	"rivuslab/lab"
)

// The value is read into b, and other is what is used.
func main() {
	var b, other bytes.Buffer
	_, _ = b.ReadFrom(strings.NewReader(lab.Source()))
	lab.Sink(other.String())
}
