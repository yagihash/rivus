package main

import (
	"compress/gzip"

	"rivuslab/lab"
)

func main() {
	r, _ := gzip.NewReader(lab.SourceReader())
	lab.SinkAny(r)
}
