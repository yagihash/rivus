package main

import (
	"crypto/sha1"

	"rivuslab/lab"
)

func main() {
	s := sha1.Sum(lab.SourceBytes())
	lab.SinkBytes(s[:])
}
