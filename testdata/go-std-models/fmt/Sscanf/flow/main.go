package main

import (
	"fmt"

	"rivuslab/lab"
)

func main() {
	var out string
	_, _ = fmt.Sscanf(lab.Source(), "name: %s", &out)
	lab.Sink(out)
}
