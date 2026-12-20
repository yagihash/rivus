package main

import (
	"encoding/csv"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(csv.NewReader(lab.SourceReader()))
}
