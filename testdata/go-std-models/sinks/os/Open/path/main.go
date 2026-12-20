package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	f, _ := os.Open(lab.Source())
	_ = f
}
