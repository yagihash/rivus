package main

import (
	"rivuslab/lab"
)

func main() {
	rc, _ := lab.SourceZipFile().Open()
	lab.SinkAny(rc)
}
