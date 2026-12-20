package main

import (
	"os"
	"os/signal"

	"rivuslab/lab"
)

func main() {
	signal.Ignore(os.Interrupt)
	lab.SinkAny(nil)
}
