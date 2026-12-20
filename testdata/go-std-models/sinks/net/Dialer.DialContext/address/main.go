package main

import (
	"context"
	"net"

	"rivuslab/lab"
)

func main() {
	d := &net.Dialer{}
	c, _ := d.DialContext(context.Background(), "tcp", lab.Source())
	_ = c
}
