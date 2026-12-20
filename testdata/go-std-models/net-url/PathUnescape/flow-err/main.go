package main

import (
	"net/url"

	"rivuslab/lab"
)

func main() {
	_, err := url.PathUnescape(lab.Source())
	lab.Sink(err.Error())
}
