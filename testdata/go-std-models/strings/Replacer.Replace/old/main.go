package main

import (
	"strings"

	"rivuslab/lab"
)

// An old string is only searched for, but the model does not tell it apart from a new one: reported, with a caveat.
func main() {
	r := strings.NewReplacer(lab.Source(), "b")
	lab.Sink(r.Replace("a"))
}
