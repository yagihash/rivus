// Package roundtripper has a RoundTripper of its own: a call of http.Client that sends what is not a constant is noted.
package roundtripper

import (
	"io"
	"net/http"
	"net/url"

	"example.com/cases/lib"
)

type rec struct{ host string }

func (r *rec) RoundTrip(req *http.Request) (*http.Response, error) {
	r.host = req.URL.Host
	return &http.Response{StatusCode: 200, Body: http.NoBody, Request: req}, nil
}

// each kind of receiver is one of the program's
type val struct{}

func (val) RoundTrip(*http.Request) (*http.Response, error) { return nil, nil }

type gen[T any] struct{}

func (*gen[T]) RoundTrip(*http.Request) (*http.Response, error) { return nil, nil }

var client = &http.Client{Transport: &rec{}}

var others = []http.RoundTripper{val{}, &gen[int]{}}

func do() {
	client.Do(&http.Request{URL: &url.URL{Host: lib.Source()}}) // @note(do)
}

func get() {
	client.Get(lib.Source()) // @note(get)
}

func head() {
	client.Head(lib.Source()) // @note(head)
}

func post(body io.Reader) {
	client.Post("http://x/", "text/plain", body) // @note(post)
}

func postForm() {
	client.PostForm("http://x/", url.Values{"a": {lib.Source()}}) // @note(postForm)
}

// only constants are sent
func constants() {
	client.Get("http://x/")
	client.Head("http://x/")
	client.Post("http://x/", "text/plain", nil)
}
