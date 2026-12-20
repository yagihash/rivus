package main

import (
	"bytes"

	"rivuslab/lab"
)

func main() {
	after, _ := bytes.CutPrefix(lab.SourceBytes(), []byte("x"))
	lab.SinkBytes(after)
}
