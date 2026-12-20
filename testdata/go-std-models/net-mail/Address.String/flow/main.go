package main

import (
	"rivuslab/lab"
)

func main() {
	lab.Sink(lab.SourceMailAddress().String())
}
