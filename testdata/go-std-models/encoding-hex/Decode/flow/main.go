package main

import (
	"encoding/hex"

	"rivuslab/lab"
)

func main() {
	dst := make([]byte, 8)
	hex.Decode(dst, lab.SourceBytes())
	lab.SinkBytes(dst)
}
