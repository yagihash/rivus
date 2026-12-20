package main

import (
	"crypto/ecdsa"

	"rivuslab/lab"
)

func main() {
	_, _, err := ecdsa.Sign(nil, nil, lab.SourceBytes())
	lab.Sink(err.Error())
}
