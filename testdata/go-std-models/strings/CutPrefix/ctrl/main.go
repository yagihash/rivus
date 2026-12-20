package main

import (
	"strings"

	"rivuslab/lab"
)

// The prefix is only compared, it is not in the result.
func main() {
	s, _ := strings.CutPrefix("abc", lab.Source())
	lab.Sink(s)
}
