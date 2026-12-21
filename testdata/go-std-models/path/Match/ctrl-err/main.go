package main

import (
	"path"

	"rivuslab/lab"
)

func main() {
	_, err := path.Match(lab.Source(), "x")
	lab.Sink(err.Error())
}
