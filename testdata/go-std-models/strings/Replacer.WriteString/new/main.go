package main

import (
	"strings"

	"rivuslab/lab"
)

// The new string of a pair is written.
func main() {
	var b strings.Builder
	strings.NewReplacer("a", lab.Source()).WriteString(&b, "a")
	lab.Sink(b.String())
}
