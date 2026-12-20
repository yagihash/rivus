package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	root, _ := os.OpenRoot("/srv")
	_ = root.RemoveAll(lab.Source())
}
