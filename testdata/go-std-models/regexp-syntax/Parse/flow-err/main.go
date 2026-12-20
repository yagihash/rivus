package main

import (
	"regexp/syntax"

	"rivuslab/lab"
)

func main() {
	_, err := syntax.Parse(lab.Source(), syntax.Perl)
	lab.Sink(err.Error())
}
