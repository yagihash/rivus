package main

import (
	"net/http/httputil"

	"rivuslab/lab"
)

func main() {
	pr := &httputil.ProxyRequest{}
	pr.SetURL(lab.SourceURL())
}
