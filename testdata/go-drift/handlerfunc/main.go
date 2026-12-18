// Package main: a function converted to http.HandlerFunc and called through http.Handler. The request that the caller
// holds reaches the sink in h9 only through (net/http.HandlerFunc).ServeHTTP.
package main

import (
	"fmt"
	"net/http"
	"os"
)

func t9(p string) { fmt.Println("t9"); os.WriteFile(p, nil, 0o600) }

func h9(w http.ResponseWriter, r *http.Request) { t9(r.URL.Path) }

func case9(w http.ResponseWriter, r *http.Request) {
	r.URL.Path = os.Getenv("DRIFT_PATH")
	var h http.Handler = http.HandlerFunc(h9)
	h.ServeHTTP(w, r)
}

// caseDirect is the same flow without http.HandlerFunc: the analysis follows it, so that the cut in case9 is at ServeHTTP.
func caseDirect(w http.ResponseWriter, r *http.Request) {
	r.URL.Path = os.Getenv("DRIFT_PATH")
	h9(w, r)
}

func main() { case9(nil, nil); caseDirect(nil, nil) }
