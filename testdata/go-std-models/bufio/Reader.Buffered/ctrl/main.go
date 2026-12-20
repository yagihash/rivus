package main

import (
	"rivuslab/lab"
)

func main() {
	lab.SinkAny(lab.SourceBufReader().Buffered())
}
