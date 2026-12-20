package main

import (
	"rivuslab/lab"
)

func main() {
	b := lab.SourceBuffer()
	_ = b.Len()
	lab.SinkAny(b)
}
