package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	_ = os.Remove(lab.Source())
}
