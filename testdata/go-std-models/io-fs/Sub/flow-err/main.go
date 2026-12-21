package main

import (
	"io/fs"

	"rivuslab/lab"
)

func main() {
	_, err := fs.Sub(nil, lab.Source())
	lab.Sink(err.Error())
}
