package main

import (
	"rivuslab/lab"
)

func main() {
	d := lab.SourceDecoder()
	d.DisallowUnknownFields()
	lab.SinkAny(d)
}
