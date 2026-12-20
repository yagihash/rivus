package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	err := os.MkdirAll(lab.Source(), 0o755)
	lab.Sink(err.Error())
}
