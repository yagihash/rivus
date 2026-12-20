package main

import (
	"net"
	"time"

	"rivuslab/lab"
)

func main() {
	c, _ := net.DialTimeout("tcp", lab.Source(), time.Second)
	_ = c
}
