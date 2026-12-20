package main

import (
	"net/textproto"

	"rivuslab/lab"
)

func main() {
	lab.Sink(textproto.CanonicalMIMEHeaderKey(lab.Source()))
}
