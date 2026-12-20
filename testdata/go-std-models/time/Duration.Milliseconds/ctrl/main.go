package main

import (
	"rivuslab/lab"
)

func main() {
	lab.SinkAny(lab.SourceDuration().Milliseconds())
}
