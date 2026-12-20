package main

import (
	"net"

	"rivuslab/lab"
)

func main() {
	d := &net.Dialer{}
	c, _ := d.Dial("tcp", lab.Source())
	_ = c
}
