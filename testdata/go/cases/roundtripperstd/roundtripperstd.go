// Package roundtripperstd has no RoundTripper of its own: the Transport is the one of the standard library, and a type
// that embeds it has its RoundTrip without writing one. A method of another signature is not one either.
package roundtripperstd

import (
	"net/http"
	"net/url"

	"example.com/cases/lib"
)

type wrapped struct{ *http.Transport }

type other struct{}

func (other) RoundTrip(url string) (*http.Response, error) { return nil, nil }

type third struct{}

func (third) RoundTrip(*http.Request) error { return nil }

func do() {
	c := &http.Client{Transport: &http.Transport{}}
	c.Do(&http.Request{URL: &url.URL{Host: lib.Source()}})
	c.Get(lib.Source())
}

func embedded() {
	c := &http.Client{Transport: wrapped{&http.Transport{}}}
	c.Get(lib.Source())
	other{}.RoundTrip(lib.Source())
	third{}.RoundTrip(nil)
}
