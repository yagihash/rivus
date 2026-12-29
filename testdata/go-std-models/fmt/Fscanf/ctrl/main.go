package main

import (
	"fmt"
	"strings"

	"rivuslab/lab"
)

// The string that is read is a constant; a value from outside is at hand and not read.
func main() {
	var out string
	_, _ = fmt.Fscanf(strings.NewReader("name bob"), "%s", &out)
	lab.Sink(out)
}
