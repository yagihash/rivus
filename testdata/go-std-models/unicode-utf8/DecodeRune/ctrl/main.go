package main

import (
	"unicode/utf8"

	"rivuslab/lab"
)

// first keeps the first of two results.
func first[A, B any](a A, _ B) A { return a }

func main() {
	lab.SinkAny(first(utf8.DecodeRune(lab.SourceBytes())))
}
