package main

import (
	"rivuslab/lab"
)

func main() {
	err := lab.SourcePipeWriter().Close()
	lab.Sink(err.Error())
}
