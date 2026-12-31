package main

import (
	"strings"

	"rivuslab/lab"
)

func main() {
	var b strings.Builder
	strings.NewReplacer("a", "b").WriteString(&b, "a")
	lab.Sink(b.String())
}
