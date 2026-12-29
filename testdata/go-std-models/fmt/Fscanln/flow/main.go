package main

import (
	"fmt"
	"strings"

	"rivuslab/lab"
)

func main() {
	var out, other string
	_, _ = fmt.Fscanln(strings.NewReader(lab.Source()), &out)
	lab.Sink(out)
	_, _ = out, other
}
