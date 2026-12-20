package main

import (
	"rivuslab/lab"
)

func main() {
	b := make([]byte, 8)
	lab.SourceLimitedReader().Read(b)
	lab.SinkBytes(b)
}
