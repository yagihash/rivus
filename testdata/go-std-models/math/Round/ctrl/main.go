package main

import (
	"math"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(math.Round(float64(lab.SourceInt())))
}
