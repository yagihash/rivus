// The app has no RoundTripper of its own: the one it uses is a dependency's.
package main

import (
	"net/http"
	"os"

	"example.com/lib"
)

// wrapped has the RoundTrip of the dependency by embedding it
type wrapped struct{ lib.Transport }

func main() {
	c := &http.Client{Transport: lib.Transport{}}
	c.Get(os.Getenv("URL"))
	w := &http.Client{Transport: wrapped{}}
	w.Get(os.Getenv("URL"))
	req, _ := http.NewRequest("GET", "http://x/", nil)
	(lib.Transport{}).RoundTrip(req) // so that the method of the dependency is read
}
