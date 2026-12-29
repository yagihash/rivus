// Package main makes requests and sends them. The case of a function is its name up to "_": one that ends in Q is
// reported where the request is sent too.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"rivusfixture/madedep"
)

func sent(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	http.DefaultClient.Do(q)
}

func withContext(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	http.DefaultClient.Do(q.WithContext(context.Background()))
}

func clone(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	http.DefaultTransport.(*http.Transport).RoundTrip(q.Clone(r.Context()))
}

func ctor(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequestWithContext(r.Context(), "GET", r.FormValue("u"), nil)
	http.DefaultClient.Do(q)
}

func send(q *http.Request) { http.DefaultClient.Do(q) }

func sentByHelper(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	send(q)
}

func build(u string) *http.Request {
	q, _ := http.NewRequest("GET", u, nil)
	return q
}

func madeByHelper(w http.ResponseWriter, r *http.Request) {
	http.DefaultClient.Do(build(r.FormValue("u")))
}

func copiedURL(w http.ResponseWriter, r *http.Request) {
	a, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	b, _ := http.NewRequest("GET", "http://a.example/", nil)
	b.URL = a.URL
	http.DefaultClient.Do(b)
}

func sscanQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	q, _ := http.NewRequest("GET", v, nil)
	fmt.Sscan(v, &q.URL.Host)
	http.DefaultClient.Do(q)
}

func unmarshalQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	q, _ := http.NewRequest("GET", v, nil)
	json.Unmarshal([]byte(v), q.URL)
	http.DefaultClient.Do(q)
}

func pathToHostQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	q.URL.Host = q.URL.Path
	http.DefaultClient.Do(q)
}

func sameValueQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	q, _ := http.NewRequest("GET", v, nil)
	q.URL.Host = v
	http.DefaultClient.Do(q)
}

func bodyValueQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	b, _ := io.ReadAll(r.Body)
	q.URL.Host = string(b)
	http.DefaultClient.Do(q)
}

func toHost(u *url.URL) { u.Host = u.Path }

func scanAndSend(q *http.Request, v string) {
	fmt.Sscan(v, &q.URL.Host)
	send(q)
}

func scannedByHelperQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	q, _ := http.NewRequest("GET", v, nil)
	scanAndSend(q, v)
}

func scannedBeforeHelperQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	q, _ := http.NewRequest("GET", v, nil)
	fmt.Sscan(v, &q.URL.Host)
	send(q)
}

func rewrittenByHelperQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	toHost(q.URL)
	http.DefaultClient.Do(q)
}

func rewrittenAndSentQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	toHost(q.URL)
	send(q)
}

func valueCopyQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	u := *q.URL
	u.Host = u.Path
	q.URL = &u
	http.DefaultClient.Do(q)
}

func reparsedQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	q.URL, _ = url.Parse(q.URL.String())
	http.DefaultClient.Do(q)
}

// newURL and fetch are a pair by the rows of made.yaml, as NewRequest and Do are: the row of newURL reads its argument
// (where use is "sink") and puts it in the host of the URL it returns, and fetch reads that host.
func newURL(host, use string) *url.URL { return &url.URL{Scheme: "http"} }

func fetch(u *url.URL) {}

func ownPair(w http.ResponseWriter, r *http.Request) { fetch(newURL(r.FormValue("h"), "sink")) }

// The call that makes the URL is no sink here, so the finding of NewRequest does not stand for the one of fetch.
func notReadQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("h")
	http.NewRequest("GET", v, nil)
	fetch(newURL(v, "other"))
}

// pass has a row of made.yaml too: what a model of the user's made of a request may be anything.
func pass(q *http.Request) *http.Request { return q }

func passedQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	http.DefaultClient.Do(pass(q))
}

func same(q *http.Request) *http.Request { return q }

// The request goes through a function of the program that returns it, so its fields are not told apart where it is sent.
func returned(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", r.FormValue("u"), nil)
	http.DefaultClient.Do(same(q))
}

// A dependency makes the request, so nothing is reported there: the finding of a call in the program that makes another
// request of the same value does not stand for the one where the request is sent.
func madeByDependencyQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	http.NewRequest("GET", v, nil)
	http.DefaultClient.Do(dep.Request(v))
}

func scanned(v string) *http.Request {
	q, _ := http.NewRequest("GET", v, nil)
	fmt.Sscan(v, &q.URL.Host)
	return q
}

// The function that wrote the request returns it: what it was given is not the caller's to see.
func returnedScannedQ(w http.ResponseWriter, r *http.Request) {
	http.DefaultClient.Do(scanned(r.FormValue("u")))
}

func scannedFrom(r *http.Request) *http.Request { return scanned(r.FormValue("u")) }

func sourceInHelperQ(w http.ResponseWriter, r *http.Request) { http.DefaultClient.Do(scannedFrom(r)) }

// The callee is given the URL of the request beside the request: that they are one object is the caller's to know.
func scanInto(q *http.Request, u *url.URL, v string) {
	fmt.Sscan(v, &u.Host)
	http.DefaultClient.Do(q)
}

func scannedBesideQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	q, _ := http.NewRequest("GET", v, nil)
	scanInto(q, q.URL, v)
}

func scanThrough(q *http.Request, u *url.URL, v string) { scanInto(q, u, v) }

func scannedBesideDeeperQ(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("u")
	q, _ := http.NewRequest("GET", v, nil)
	scanThrough(q, q.URL, v)
}

// onlyWritten has no finding where the request is made: the one where it is sent stays.
func onlyWritten(w http.ResponseWriter, r *http.Request) {
	q, _ := http.NewRequest("GET", "http://a.example/", nil)
	q.URL.Host = r.FormValue("h")
	http.DefaultClient.Do(q)
}

func main() {
	for _, h := range []http.HandlerFunc{sent, withContext, clone, ctor, sentByHelper, madeByHelper, copiedURL, sscanQ,
		unmarshalQ, scannedByHelperQ, scannedBeforeHelperQ, pathToHostQ, sameValueQ, bodyValueQ, rewrittenByHelperQ, rewrittenAndSentQ, valueCopyQ, reparsedQ,
		ownPair, passedQ, returned,
		madeByDependencyQ, notReadQ, returnedScannedQ, sourceInHelperQ, scannedBesideQ, scannedBesideDeeperQ, onlyWritten} {
		http.Handle("/", h)
	}
}
