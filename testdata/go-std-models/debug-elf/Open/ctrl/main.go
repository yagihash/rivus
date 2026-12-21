package main

import (
	"debug/elf"

	"rivuslab/lab"
)

// first keeps the first of two results.
func first[A, B any](a A, _ B) A { return a }

func main() {
	lab.SinkAny(first(elf.Open(lab.Source())))
}
