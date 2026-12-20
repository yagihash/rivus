package main

import (
	"net/url"

	"rivuslab/lab"
)

func main() {
	r, _ := url.JoinPath(lab.Source(), "a")
	lab.Sink(r)
}
