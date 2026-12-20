package main

import (
	"sort"

	"rivuslab/lab"
)

func main() {
	x := []float64{float64(lab.SourceInt())}
	sort.Float64s(x)
	lab.SinkAny(x)
}
