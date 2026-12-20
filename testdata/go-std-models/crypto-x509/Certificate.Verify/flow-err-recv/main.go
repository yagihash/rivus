package main

import (
	"crypto/x509"

	"rivuslab/lab"
)

func main() {
	_, err := lab.SourceCert().Verify(x509.VerifyOptions{})
	lab.Sink(err.Error())
}
