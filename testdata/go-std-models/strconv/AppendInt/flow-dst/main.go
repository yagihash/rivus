package main

import (
	"strconv"

	"rivuslab/lab"
)

func main() {
	lab.SinkBytes(strconv.AppendInt(lab.SourceBytes(), 1, 10))
}
