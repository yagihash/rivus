package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	root, _ := os.OpenRoot("/srv")
	f, _ := root.Open(lab.Source())
	_ = f
}
