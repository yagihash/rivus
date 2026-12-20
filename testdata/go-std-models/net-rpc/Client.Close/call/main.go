package main

import (
	"net/rpc"

	"rivuslab/lab"
)

func main() {
	_ = (&rpc.Client{}).Close()
	lab.SinkAny(nil)
}
