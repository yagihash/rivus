package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	_ = os.RemoveAll(lab.Source())
}
