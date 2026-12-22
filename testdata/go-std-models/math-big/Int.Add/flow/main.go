package main

import (
	"math/big"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(new(big.Int).Add(new(big.Int), lab.SourceBigInt()))
}
