// Package redirected: an assignment to the URL of a request sends it elsewhere, also where no function that sends is
// seen (the Director and the Rewrite of a httputil.ReverseProxy).
package redirected

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"
)

const backend = "backend.internal"

func rewriteSent(c *http.Client, r *http.Request) { // @source(rewriteSent)
	r.URL.Host = r.FormValue("h") // @sink(rewriteSent)
	c.Do(r)
}

// Reported though nothing sends the request: the assignment is the sink.
func rewriteNotSent(r *http.Request) { // @source(rewriteNotSent)
	r.URL.Host = r.Header.Get("X-Forwarded-Host") // @sink(rewriteNotSent)
}

func forward(c *http.Client, r *http.Request) { // @source(forward)
	out, _ := http.NewRequest("GET", "http://a", nil)
	out.URL = r.URL // @sink(forward)
	c.Do(out)
}

// The three "ThenFix" are reported though the host is overwritten before the request is sent: the assignments are
// judged one by one, not in order.
func takeThenFix(c *http.Client, r *http.Request) { // @source(takeThenFix)
	out, _ := http.NewRequest("GET", "http://a", nil)
	out.URL = r.URL // @sink(takeThenFix)
	out.URL.Host = backend
	c.Do(out)
}

func copyThenFix(c *http.Client, r *http.Request) { // @source(copyThenFix)
	u := *r.URL
	u.Host = backend
	out, _ := http.NewRequest("GET", "http://a", nil)
	out.URL = &u // @sink(copyThenFix)
	c.Do(out)
}

func literalThenFix(c *http.Client, r *http.Request) { // @source(literalThenFix)
	out := &http.Request{URL: r.URL} // @sink(literalThenFix)
	out.URL.Host = backend
	c.Do(out)
}

func fixedDirect(c *http.Client, r *http.Request) {
	r.URL.Host = backend
	c.Do(r)
}

func cloneThenFix(c *http.Client, r *http.Request) {
	out := r.Clone(context.Background())
	out.URL.Host = backend
	c.Do(out)
}

func cloneThenReplace(c *http.Client, r *http.Request) {
	out := r.Clone(context.Background())
	out.URL = &url.URL{Scheme: "https", Host: backend, Path: r.URL.Path, RawQuery: r.URL.RawQuery}
	c.Do(out)
}

func fixedParse(c *http.Client, r *http.Request) {
	out, _ := http.NewRequest("GET", "http://a", nil)
	out.URL, _ = url.Parse("https://backend.internal/" + r.URL.Path)
	c.Do(out)
}

type header struct{ next http.RoundTripper }

func (h header) RoundTrip(q *http.Request) (*http.Response, error) {
	q.Header.Set("X", "1")
	q.URL.RawQuery = q.Header.Get("X-Query")
	return h.next.RoundTrip(q)
}

func directorFixed() *httputil.ReverseProxy {
	return &httputil.ReverseProxy{Director: func(q *http.Request) {
		q.URL.Scheme = "https"
		q.URL.Host = backend
	}}
}

func directorHost() *httputil.ReverseProxy {
	return &httputil.ReverseProxy{Director: func(q *http.Request) { // @source(directorHost)
		q.URL.Host = q.Header.Get("X-Backend") // @sink(directorHost)
	}}
}

func directorURL() *httputil.ReverseProxy {
	return &httputil.ReverseProxy{Director: func(q *http.Request) { // @source(directorURL)
		q.URL, _ = url.Parse(q.URL.Query().Get("to")) // @sink(directorURL)
	}}
}

func rewriteFixed() *httputil.ReverseProxy {
	return &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) {
		pr.Out.URL.Host = backend
	}}
}

func rewriteHost(w http.ResponseWriter, r *http.Request) { // @source(rewriteHost)
	to := r.FormValue("to")
	p := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) {
		pr.Out.URL.Host = to // @sink(rewriteHost)
	}}
	p.ServeHTTP(w, r)
}
