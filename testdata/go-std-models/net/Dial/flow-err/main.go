package main

import (
	"net"

	"rivuslab/lab"
)

func main() {
	_, err := net.Dial("tcp", lab.Source())
	lab.Sink(err.Error())
}
