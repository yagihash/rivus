package main

import (
	"flag"
	"strings"

	"rivuslab/lab"
)

func main() {
	_ = strings.Join
	lab.SinkAny(strings.Join(flag.Args(), " "))
}
