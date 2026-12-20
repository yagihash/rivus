package main

import (
	"strings"

	"rivuslab/lab"
)

func main() {
	s, _ := strings.CutPrefix(lab.Source(), "a")
	lab.Sink(s)
}
