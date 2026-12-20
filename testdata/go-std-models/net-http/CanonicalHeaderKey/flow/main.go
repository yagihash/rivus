package main

import (
	"net/http"

	"rivuslab/lab"
)

func main() {
	lab.Sink(http.CanonicalHeaderKey(lab.Source()))
}
