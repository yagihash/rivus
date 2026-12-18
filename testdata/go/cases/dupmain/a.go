// Package main has two main functions (here and in b.go): it does not compile. The flow in b.go is real.
package main

import "net/http"

func main() {
	http.ListenAndServe(":8080", nil)
}
