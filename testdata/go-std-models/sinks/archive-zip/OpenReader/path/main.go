package main

import (
	"archive/zip"

	"rivuslab/lab"
)

func main() {
	r, _ := zip.OpenReader(lab.Source())
	_ = r
}
