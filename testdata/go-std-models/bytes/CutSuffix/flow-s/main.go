package main

import (
	"bytes"

	"rivuslab/lab"
)

func main() {
	after, _ := bytes.CutSuffix(lab.SourceBytes(), []byte("x"))
	lab.SinkBytes(after)
}
