package main

import (
	"encoding/asn1"

	"rivuslab/lab"
)

func main() {
	b, _ := asn1.Marshal(lab.Source())
	lab.SinkBytes(b)
}
