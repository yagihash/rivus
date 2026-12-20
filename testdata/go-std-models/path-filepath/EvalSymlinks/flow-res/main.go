package main

import (
	"path/filepath"

	"rivuslab/lab"
)

func main() {
	p, _ := filepath.EvalSymlinks(lab.Source())
	lab.Sink(p)
}
