package main

import (
	"strings"

	"rivuslab/lab"
)

func main() {
	r := strings.NewReplacer("a", "b")
	lab.Sink(r.Replace(lab.Source()))
}
