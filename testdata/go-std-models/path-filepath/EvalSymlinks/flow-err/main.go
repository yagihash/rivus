package main

import (
	"path/filepath"

	"rivuslab/lab"
)

func main() {
	_, err := filepath.EvalSymlinks(lab.Source())
	lab.Sink(err.Error())
}
