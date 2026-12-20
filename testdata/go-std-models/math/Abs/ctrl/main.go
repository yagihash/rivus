package main

import (
	"math"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(math.Abs(float64(lab.SourceInt())))
}
