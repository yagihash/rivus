package main

import (
	"crypto/x509"

	"rivuslab/lab"
)

func main() {
	c := &x509.Certificate{}
	_, err := c.Verify(x509.VerifyOptions{DNSName: lab.Source()})
	lab.Sink(err.Error())
}
