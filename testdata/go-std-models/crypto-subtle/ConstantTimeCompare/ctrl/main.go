package main

import (
	"crypto/subtle"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(subtle.ConstantTimeCompare(lab.SourceBytes(), nil))
}
