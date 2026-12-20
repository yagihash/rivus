package main

import (
	"rivuslab/lab"
)

func main() {
	lab.SinkAny(lab.SourceTime().AddDate(0, 0, 1))
}
