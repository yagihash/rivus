// Package main holds the calls whose callee the graph of `rivus index` must not report as "none".
package main

import (
	"fmt"
	"net/http"
)

func t9() { fmt.Println("t9") }

func h9(w http.ResponseWriter, r *http.Request) { t9() }

// refOnce names h9 once as a value (the conversion to http.HandlerFunc): the graph has one reference, not two.
func refOnce(w http.ResponseWriter, r *http.Request) {
	var h http.Handler = http.HandlerFunc(h9)
	h.ServeHTTP(w, r)
}

// onTheSpot calls closures that it makes in the call: each is the one callee that the code names, so the call is static.
func onTheSpot() {
	go func() { t9() }()
	defer func() { t9() }()
	func() { t9() }()
}

func main() { refOnce(nil, nil); onTheSpot() }
