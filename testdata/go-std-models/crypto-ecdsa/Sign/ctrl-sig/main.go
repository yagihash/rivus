package main

import (
	"crypto/ecdsa"

	"rivuslab/lab"
)

func main() {
	r, _, _ := ecdsa.Sign(nil, nil, lab.SourceBytes())
	lab.SinkAny(r)
}
