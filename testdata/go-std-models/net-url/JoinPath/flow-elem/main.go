package main

import (
	"net/url"

	"rivuslab/lab"
)

func main() {
	r, _ := url.JoinPath("http://x/", "a", lab.Source())
	lab.Sink(r)
}
