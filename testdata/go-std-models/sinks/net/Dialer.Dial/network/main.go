package main

import (
	"net"

	"rivuslab/lab"
)

func main() {
	d := &net.Dialer{}
	c, _ := d.Dial(lab.Source(), "example.com:80")
	_ = c
}
