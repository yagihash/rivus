package main

import (
	"math/big"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(lab.SourceBigInt().Add(new(big.Int), new(big.Int)))
}
