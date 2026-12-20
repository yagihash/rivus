package main

import (
	"rivuslab/lab"
)

func main() {
	a := lab.SourceAddr().As16()
	lab.SinkBytes(a[:])
}
