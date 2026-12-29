// Package unreadnegative: what a function that is not read had is said by a summary also for an element that is no
// parameter (the value of recover()), and the caller that applies the summary notes it for what the element is there.
package unreadnegative

import "net/http"

// Reporter has no implementation here: its method is not read.
type Reporter interface{ Report(v any) }

var reporter Reporter

// The request is thrown, and what recover() gives is handed to the unread method, which may have written its URL.
func thrown(_ http.ResponseWriter, r *http.Request) { // @source(thrown)
	handRecovered(r)
	http.DefaultClient.Do(r) // @sink(thrown)
}

func handRecovered(r *http.Request) {
	defer func() {
		reporter.Report(recover())
	}()
	panic(r)
}

// What is thrown is not handed on: the received request is sent as it was received.
func kept(_ http.ResponseWriter, r *http.Request) {
	dropRecovered(r)
	http.DefaultClient.Do(r) // @sink(none)
}

func dropRecovered(r *http.Request) {
	defer func() {
		recover()
	}()
	panic(r)
}

// The deferred function itself calls recover(): what it hands on is its own element, and the request that it sends beside
// it is the object that was thrown, so it is reported where it is sent too.
func beside(_ http.ResponseWriter, r *http.Request) { // @source(beside)
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil) // @sink(beside)
	defer sendRecovered(q)
	panic(q)
}

func sendRecovered(q *http.Request) {
	reporter.Report(recover())
	http.DefaultClient.Do(q) // @sink(beside)
}

// The recovered value is called: which function it is is not known.
func called(_ http.ResponseWriter, r *http.Request) {
	callRecovered()
}

func callRecovered() {
	defer func() {
		recover().(func())()
	}()
	panic(func() {})
}

// What is handed on can be an element of the object that the function returns: the caller notes it for what it puts
// there, and the field's host that it sends is then not only what was received.
type box struct {
	req   *http.Request
	lines chan string
}

func newBox() *box {
	b := &box{lines: make(chan string)}
	go func() {
		for v := range b.lines {
			http.Get(v) // @sink(filled)
		}
	}()
	reporter.Report(b.req)
	return b
}

func filled(_ http.ResponseWriter, r *http.Request) { // @source(filled)
	b := newBox()
	b.req = r
	b.lines <- r.FormValue("u")
	http.DefaultClient.Do(b.req) // @sink(filled)
}
