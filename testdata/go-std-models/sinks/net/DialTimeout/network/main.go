package main

import (
	"net"
	"time"

	"rivuslab/lab"
)

func main() {
	c, _ := net.DialTimeout(lab.Source(), "example.com:80", time.Second)
	_ = c
}
