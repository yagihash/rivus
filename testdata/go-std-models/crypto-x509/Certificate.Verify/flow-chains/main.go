package main

import (
	"crypto/x509"

	"rivuslab/lab"
)

func main() {
	chains, _ := lab.SourceCert().Verify(x509.VerifyOptions{})
	lab.SinkAny(chains)
}
