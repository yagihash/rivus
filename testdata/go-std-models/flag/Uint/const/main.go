package main

import (
	"flag"
	"strings"

	"rivuslab/lab"
)

func main() {
	_ = strings.Join
	lab.SinkAny(*flag.Uint("y", 0, ""))
}
