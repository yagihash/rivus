package main

import (
	"rivuslab/lab"
)

func main() {
	b := make([]byte, 8)
	lab.SourceBigInt().FillBytes(b)
	lab.SinkBytes(b)
}
