package main

import (
	"crypto/tls"

	"rivuslab/lab"
)

func main() {
	c, _ := tls.Dial(lab.Source(), "example.com:443", nil)
	_ = c
}
