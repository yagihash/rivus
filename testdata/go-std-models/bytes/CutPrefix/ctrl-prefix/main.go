package main

import (
	"bytes"

	"rivuslab/lab"
)

func main() {
	after, _ := bytes.CutPrefix([]byte("xy"), lab.SourceBytes())
	lab.SinkBytes(after)
}
