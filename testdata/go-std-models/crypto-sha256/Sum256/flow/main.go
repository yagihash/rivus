package main

import (
	"crypto/sha256"

	"rivuslab/lab"
)

func main() {
	s := sha256.Sum256(lab.SourceBytes())
	lab.SinkBytes(s[:])
}
