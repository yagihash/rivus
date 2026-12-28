package taint

import "testing"

// An assignment to the host of a request's URL is a place of ssrf (testdata/go/cases/redirected).
func TestRedirectedRequest(t *testing.T) { checkCase(t, "redirected") }
