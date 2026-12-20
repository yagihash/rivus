package main

import (
	"encoding/base64"

	"rivuslab/lab"
)

func main() {
	r, _ := base64.StdEncoding.AppendDecode(nil, lab.SourceBytes())
	lab.SinkBytes(r)
}
