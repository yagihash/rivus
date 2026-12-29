package main

import (
	"fmt"
	"strings"

	"rivuslab/lab"
)

func main() {
	var out, other string
	_, _ = fmt.Fscanf(strings.NewReader(lab.Source()), "%s", &out)
	lab.Sink(out)
	_, _ = out, other
}
