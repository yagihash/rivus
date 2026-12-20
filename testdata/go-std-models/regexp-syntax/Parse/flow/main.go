package main

import (
	"regexp/syntax"

	"rivuslab/lab"
)

func main() {
	r, _ := syntax.Parse(lab.Source(), syntax.Perl)
	lab.SinkAny(r)
}
