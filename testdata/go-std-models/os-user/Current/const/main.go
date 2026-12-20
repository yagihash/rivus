package main

import (
	"os/user"

	"rivuslab/lab"
)

// first keeps the first of two results.
func first[A, B any](a A, _ B) A { return a }

func main() {
	lab.SinkAny(first(user.Current()))
}
