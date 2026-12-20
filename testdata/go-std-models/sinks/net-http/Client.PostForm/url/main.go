package main

import (
	"net/http"
	"net/url"

	"rivuslab/lab"
)

func main() {
	c := &http.Client{}
	r, _ := c.PostForm(lab.Source(), url.Values{})
	_ = r
}
