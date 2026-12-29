package main

import (
	"fmt"

	"rivuslab/lab"
)

func main() {
	var out, other string
	_, _ = fmt.Sscanln(lab.Source(), &out)
	lab.Sink(out)
	_, _ = out, other
}
