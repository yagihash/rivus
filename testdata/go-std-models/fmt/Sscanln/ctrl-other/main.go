package main

import (
	"fmt"

	"rivuslab/lab"
)

// What is read goes into out; other is not written by the call.
func main() {
	var out, other string
	_, _ = fmt.Sscanln(lab.Source(), &out)
	lab.Sink(other)
	_, _ = out, other
}
