package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	f, err := os.Create(lab.Source())
	if err != nil {
		return
	}
	lab.Sink(f.Name())
}
