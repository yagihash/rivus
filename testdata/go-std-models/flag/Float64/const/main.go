package main

import (
	"flag"
	"strings"

	"rivuslab/lab"
)

func main() {
	_ = strings.Join
	lab.SinkAny(*flag.Float64("y", 0, ""))
}
