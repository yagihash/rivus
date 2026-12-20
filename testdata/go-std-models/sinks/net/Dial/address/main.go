package main

import (
	"net"

	"rivuslab/lab"
)

func main() {
	c, _ := net.Dial("tcp", lab.Source())
	_ = c
}
