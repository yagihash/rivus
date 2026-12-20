package main

import (
	"net/url"

	"rivuslab/lab"
)

func main() {
	r, _ := url.PathUnescape(lab.Source())
	lab.Sink(r)
}
