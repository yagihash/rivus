package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	root, _ := os.OpenRoot("/srv")
	f, _ := root.OpenFile(lab.Source(), os.O_RDWR, 0o644)
	_ = f
}
