package main

import (
	"context"
	"net"

	"rivuslab/lab"
)

func main() {
	d := &net.Dialer{}
	c, _ := d.DialContext(context.Background(), lab.Source(), "example.com:80")
	_ = c
}
