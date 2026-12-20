package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"

	"rivuslab/lab"
)

func main() {
	k, _ := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), lab.SourceBytes())
	lab.SinkAny(k)
}
