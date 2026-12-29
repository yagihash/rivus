// Package clientdo: the error of (*http.Client).Do quotes the URL and the method of the request, and nothing of its header
// or body.
package clientdo

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"example.com/cases/lib"
)

func newRequestURL() {
	v := lib.Source() // @source(newRequestURL)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(newRequestURL)
}

func withContext() {
	v := lib.Source() // @source(withContext)
	q, _ := http.NewRequestWithContext(context.Background(), "GET", "http://x/"+v, nil)
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(withContext)
}

func get() {
	v := lib.Source() // @source(get)
	_, err := http.Get("http://x/" + v)
	lib.Sink(err.Error()) // @sink(get)
}

func setURL() {
	v := lib.Source() // @source(setURL)
	q, _ := http.NewRequest("GET", "http://x/", nil)
	u, _ := url.Parse(v)
	q.URL = u
	_, err := http.DefaultClient.Do(q) // @sink(setURL)
	lib.Sink(err.Error())              // @sink(setURL)
}

func setPath() {
	v := lib.Source() // @source(setPath)
	q, _ := http.NewRequest("GET", "http://x/", nil)
	q.URL.Path = v
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(setPath)
}

func literalURL() {
	v := lib.Source() // @source(literalURL)
	u := &url.URL{Scheme: "http", Host: v}
	_, err := http.DefaultClient.Do(&http.Request{URL: u}) // @sink(literalURL)
	lib.Sink(err.Error())                                  // @sink(literalURL)
}

func method() {
	v := lib.Source() // @source(method)
	q, _ := http.NewRequest(v, "http://x/", nil)
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(method)
}

func newRequestBody() {
	v := lib.Source() // @source(newRequestBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(none)
}

func setBody() {
	v := lib.Source() // @source(setBody)
	q, _ := http.NewRequest("POST", "http://x/", nil)
	q.Body = io.NopCloser(strings.NewReader(v))
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(none)
}

func setHeader() {
	v := lib.Source() // @source(setHeader)
	q, _ := http.NewRequest("GET", "http://x/", nil)
	q.Header.Set("X", v)
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(none)
}

func literalHeader() {
	v := lib.Source() // @source(literalHeader)
	u := &url.URL{Scheme: "http", Host: "x"}
	_, err := http.DefaultClient.Do(&http.Request{URL: u, Header: http.Header{"X": {v}}})
	lib.Sink(err.Error()) // @sink(none)
}

// send is summarized once: what moves is decided by what each caller put in the request. It takes the request by value,
// as a *http.Request parameter is a source of its own.
func send(c *http.Client, q http.Request) error {
	_, err := c.Do(&q)
	return err
}

func sendURL(c *http.Client) {
	v := lib.Source() // @source(sendURL)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(send(c, *q).Error()) // @sink(sendURL)
}

func sendHeader(c *http.Client) {
	v := lib.Source() // @source(sendHeader)
	q, _ := http.NewRequest("GET", "http://x/", nil)
	q.Header.Set("X", v)
	lib.Sink(send(c, *q).Error()) // @sink(none)
}
