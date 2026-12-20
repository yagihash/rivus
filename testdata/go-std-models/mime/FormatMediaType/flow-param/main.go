package main

import (
	"mime"

	"rivuslab/lab"
)

func main() {
	lab.Sink(mime.FormatMediaType("text/plain", lab.SourceMap()))
}
