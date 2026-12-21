package main

import (
	"io/ioutil"

	"rivuslab/lab"
)

func main() {
	f, _ := ioutil.TempFile(lab.Source(), "x")
	_ = f
}
