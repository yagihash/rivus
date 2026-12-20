package main

import (
	"net/http/httputil"

	"rivuslab/lab"
)

func main() {
	p := httputil.NewSingleHostReverseProxy(lab.SourceURL())
	_ = p
}
