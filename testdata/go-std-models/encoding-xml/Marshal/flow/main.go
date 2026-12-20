package main

import (
	"encoding/xml"

	"rivuslab/lab"
)

func main() {
	b, _ := xml.Marshal(lab.Source())
	lab.SinkBytes(b)
}
