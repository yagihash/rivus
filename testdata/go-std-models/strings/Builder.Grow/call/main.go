package main

import (
	"rivuslab/lab"
)

func main() {
	lab.SourceBuilder().Grow(8)
	lab.SinkAny(nil)
}
