package main

import (
	"encoding/xml"

	"rivuslab/lab"
)

func main() {
	_, err := xml.Marshal(lab.Source())
	lab.Sink(err.Error())
}
