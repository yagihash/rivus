package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	root, _ := os.OpenRoot("/srv")
	f, _ := root.Create(lab.Source())
	_ = f
}
