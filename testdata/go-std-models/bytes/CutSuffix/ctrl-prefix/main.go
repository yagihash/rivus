package main

import (
	"bytes"

	"rivuslab/lab"
)

func main() {
	after, _ := bytes.CutSuffix([]byte("xy"), lab.SourceBytes())
	lab.SinkBytes(after)
}
