package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	_, err := os.ReadDir(lab.Source())
	lab.Sink(err.Error())
}
