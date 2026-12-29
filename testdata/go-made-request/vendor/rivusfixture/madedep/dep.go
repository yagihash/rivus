// Package dep makes a request for the program: it is a dependency, where no finding is reported.
package dep

import "net/http"

// Request is a request for u.
func Request(u string) *http.Request {
	q, _ := http.NewRequest("GET", u, nil)
	return q
}
