// Package lib is a dependency that has a RoundTripper.
package lib

import "net/http"

type Transport struct{}

func (Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(req)
}
