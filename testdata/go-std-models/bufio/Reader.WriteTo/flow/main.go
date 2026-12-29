package main

import (
	"bufio"
	"bytes"
	"strings"

	"rivuslab/lab"
)

func main() {
	var w bytes.Buffer
	_, _ = bufio.NewReader(strings.NewReader(lab.Source())).WriteTo(&w)
	lab.Sink(w.String())
}
