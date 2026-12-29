package main

import (
	"fmt"
	"strings"

	"rivuslab/lab"
)

// What is read goes into out; other is not written by the call.
func main() {
	var out, other string
	_, _ = fmt.Fscanln(strings.NewReader(lab.Source()), &out)
	lab.Sink(other)
	_, _ = out, other
}
