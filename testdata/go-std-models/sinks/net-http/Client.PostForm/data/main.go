package main

import (
	"net/http"
	"net/url"

	"rivuslab/lab"
)

func main() {
	c := &http.Client{}
	r, _ := c.PostForm("https://example.com/", url.Values{"k": {lab.Source()}})
	_ = r
}
