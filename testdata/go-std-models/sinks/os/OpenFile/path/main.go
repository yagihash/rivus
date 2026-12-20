package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	f, _ := os.OpenFile(lab.Source(), os.O_RDWR, 0o644)
	_ = f
}
