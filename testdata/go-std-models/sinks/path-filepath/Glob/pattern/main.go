package main

import (
	"path/filepath"

	"rivuslab/lab"
)

func main() {
	m, _ := filepath.Glob(lab.Source())
	_ = m
}
