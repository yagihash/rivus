package main

import (
	"os"

	"rivuslab/lab"
)

func main() {
	_ = os.Rename("/srv/old", lab.Source())
}
