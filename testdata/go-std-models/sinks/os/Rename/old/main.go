package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	_ = os.Rename(lab.Source(), "/srv/new")
}
