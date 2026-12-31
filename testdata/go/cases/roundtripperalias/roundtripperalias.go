// Package roundtripperalias has one RoundTripper of its own, whose signature is written with aliases.
package roundtripperalias

import (
	"net/http"

	"example.com/cases/lib"
)

type (
	req  = http.Request
	resp = http.Response
)

type aliased struct{}

func (aliased) RoundTrip(*req) (*resp, error) { return nil, nil }

func get() {
	c := &http.Client{Transport: aliased{}}
	c.Get(lib.Source()) // @note(get)
}
