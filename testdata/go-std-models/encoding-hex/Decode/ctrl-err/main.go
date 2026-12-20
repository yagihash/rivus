package main

import (
	"encoding/hex"

	"rivuslab/lab"
)

func main() {
	_, err := hex.Decode(make([]byte, 8), lab.SourceBytes())
	lab.Sink(err.Error())
}
