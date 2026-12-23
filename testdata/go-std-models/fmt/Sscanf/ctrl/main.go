package main

import (
	"fmt"

	"rivuslab/lab"
)

// The source is the format, not the string that is read: nothing of it is stored.
func main() {
	var out string
	_, _ = fmt.Sscanf("name: bob", lab.Source(), &out)
	lab.Sink(out)
}
