package main

import (
	"go/types"

	"rivuslab/lab"
)

func main() {
	var s types.Scope
	lab.SinkAny(s.Lookup(lab.Source()))
}
