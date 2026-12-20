package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"

	"rivuslab/lab"
)

func main() {
	_, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), lab.SourceBytes())
	lab.Sink(err.Error())
}
