package main

import (
	"runtime/pprof"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(pprof.Lookup(lab.Source()))
}
