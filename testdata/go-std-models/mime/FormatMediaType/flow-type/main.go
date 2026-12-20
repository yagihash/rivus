package main

import (
	"mime"

	"rivuslab/lab"
)

func main() {
	lab.Sink(mime.FormatMediaType(lab.Source(), nil))
}
