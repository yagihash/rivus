package main

import (
	"encoding/binary"

	"rivuslab/lab"
)

// first keeps the first of two results.
func first[A, B any](a A, _ B) A { return a }

func main() {
	lab.SinkAny(first(binary.Uvarint(lab.SourceBytes())))
}
