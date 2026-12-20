package main

import (
	"crypto/tls"

	"rivuslab/lab"
)

func main() {
	c, _ := tls.Dial("tcp", lab.Source(), nil)
	_ = c
}
