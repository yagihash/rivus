package main

import (
	"sync"

	"rivuslab/lab"
)

func main() {
	sync.NewCond(&sync.Mutex{}).Broadcast()
	lab.SinkAny(nil)
}
