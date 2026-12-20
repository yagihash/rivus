package main

import (
	"context"

	"rivuslab/lab"
)

func main() {
	lab.Sink(context.Cause(lab.SourceContext()).Error())
}
