package main

import (
	"rivuslab/lab"
)

func main() {
	lab.SinkBytes(lab.SourceBigInt().FillBytes(make([]byte, 8)))
}
