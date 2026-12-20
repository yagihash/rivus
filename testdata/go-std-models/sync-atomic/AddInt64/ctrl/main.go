package main

import (
	"sync/atomic"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(atomic.AddInt64(new(int64), int64(lab.SourceInt())))
}
