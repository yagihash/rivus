package main

import (
	"strconv"

	"rivuslab/lab"
)

func main() {
	lab.SinkBytes(strconv.AppendInt(nil, int64(lab.SourceInt()), 10))
}
