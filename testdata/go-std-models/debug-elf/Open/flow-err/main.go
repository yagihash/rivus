package main

import (
	"debug/elf"

	"rivuslab/lab"
)

func main() {
	_, err := elf.Open(lab.Source())
	lab.Sink(err.Error())
}
