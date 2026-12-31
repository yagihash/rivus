package main

import (
	"strings"

	"rivuslab/lab"
)

// The new string of a pair is in the result.
func main() {
	r := strings.NewReplacer("a", lab.Source())
	lab.Sink(r.Replace("a"))
}
