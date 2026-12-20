package main

import (
	"io/fs"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(fs.FileMode(lab.SourceInt()).IsRegular())
}
