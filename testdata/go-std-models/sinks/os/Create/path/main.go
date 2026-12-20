package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	f, _ := os.Create(lab.Source())
	_ = f
}
