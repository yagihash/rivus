package main

import (
	"encoding/base64"

	"rivuslab/lab"
)

func main() {
	_, err := base64.StdEncoding.AppendDecode(nil, lab.SourceBytes())
	lab.Sink(err.Error())
}
