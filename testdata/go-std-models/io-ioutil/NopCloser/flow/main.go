package main

import (
	"io/ioutil"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(ioutil.NopCloser(lab.SourceReader()))
}
