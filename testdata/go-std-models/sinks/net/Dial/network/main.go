package main

import (
	"net"

	"rivuslab/lab"
)

func main() {
	c, _ := net.Dial(lab.Source(), "example.com:80")
	_ = c
}
