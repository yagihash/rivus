package main

import (
	"go/constant"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(constant.MakeInt64(int64(lab.SourceInt())))
}
