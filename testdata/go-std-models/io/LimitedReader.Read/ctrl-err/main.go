package main

import (
	"rivuslab/lab"
)

func main() {
	_, err := lab.SourceLimitedReader().Read(make([]byte, 8))
	lab.Sink(err.Error())
}
