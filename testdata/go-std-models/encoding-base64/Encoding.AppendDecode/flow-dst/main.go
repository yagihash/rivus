package main

import (
	"encoding/base64"

	"rivuslab/lab"
)

func main() {
	r, _ := base64.StdEncoding.AppendDecode(lab.SourceBytes(), nil)
	lab.SinkBytes(r)
}
