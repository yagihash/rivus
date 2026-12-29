package main

import (
	"bytes"
	"strings"

	"rivuslab/lab"
)

func main() {
	var b bytes.Buffer
	_, _ = b.ReadFrom(strings.NewReader(lab.Source()))
	lab.Sink(b.String())
}
