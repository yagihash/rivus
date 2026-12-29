// Package main writes the URL of requests and sends them, with the bundled rules only. The case of a function is its
// name up to "_": one that ends in Q has one ssrf finding, one that ends in X one xss finding, one that ends in C an xss and a
// command_injection finding, any other has none. The cases whose name has "Fixed" write a
// fixed host over a value from outside and are reported all the same: the order of writes is not followed.
package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
)

// sent where the request is sent

func doQ(w http.ResponseWriter, r *http.Request) {
	r.URL.Host = r.Header.Get("X-Backend")
	_, _ = http.DefaultClient.Do(r)
}

func transportQ(w http.ResponseWriter, r *http.Request) {
	r.URL.Host = r.Host
	_, _ = (&http.Transport{}).RoundTrip(r)
}

func roundTripperQ(w http.ResponseWriter, r *http.Request) {
	out := r.Clone(r.Context())
	out.URL.Host = r.URL.Query().Get("h")
	_, _ = http.DefaultTransport.RoundTrip(out)
}

func parsedQ(w http.ResponseWriter, r *http.Request) {
	out, _ := http.NewRequest("GET", "http://a.example/", nil)
	out.URL, _ = url.Parse(r.FormValue("u"))
	_, _ = http.DefaultClient.Do(out)
}

func forwardQ(w http.ResponseWriter, r *http.Request) {
	out, _ := http.NewRequest("GET", "http://a.example/", nil)
	out.URL = r.URL
	_, _ = http.DefaultClient.Do(out)
}

// sent when Director or Rewrite returns

var target = &url.URL{Scheme: "http", Host: "a.example"}

var directorQ = &httputil.ReverseProxy{Director: func(r *http.Request) {
	r.URL.Scheme = "http"
	r.URL.Host = r.Header.Get("X-Backend")
}}

func rewriteQ(w http.ResponseWriter, r *http.Request) {
	h := r.FormValue("h")
	p := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) { pr.Out.URL.Host = h }}
	p.ServeHTTP(w, r)
}

var fixedDirector = &httputil.ReverseProxy{Director: func(r *http.Request) {
	r.URL.Scheme = "http"
	r.URL.Host = "a.example"
	r.Header.Set("X-Forwarded-Host", r.Host)
}}

var joinDirector = &httputil.ReverseProxy{Director: func(r *http.Request) {
	r.URL = target.JoinPath(r.URL.Path)
}}

var resolveDirector = &httputil.ReverseProxy{Director: func(r *http.Request) {
	r.URL = target.ResolveReference(&url.URL{Path: r.URL.Path})
}}

var setURL = &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) { pr.SetURL(target) }}

var single = httputil.NewSingleHostReverseProxy(target)

// not the host, or not sent

func header(w http.ResponseWriter, r *http.Request) {
	r.Header.Set("X-Forwarded-Host", r.Host)
	r.URL.RawQuery = r.FormValue("q")
	_, _ = http.DefaultClient.Do(r)
}

func notSent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Host = r.Host
		next.ServeHTTP(w, r)
	})
}

// relayed as it was received

func relay(w http.ResponseWriter, r *http.Request) { _, _ = http.DefaultTransport.RoundTrip(r) }

func relayHelper(w http.ResponseWriter, r *http.Request) { relayHelper_send(os.Stderr, r) }
func relayHelper_send(_ any, r *http.Request)            { _, _ = http.DefaultTransport.RoundTrip(r) }

type wrapper struct{ base http.RoundTripper }

func (t *wrapper) RoundTrip(r *http.Request) (*http.Response, error) { return t.base.RoundTrip(r) }

type shallow struct{ base http.RoundTripper }

func (t *shallow) RoundTrip(r *http.Request) (*http.Response, error) {
	c := new(http.Request)
	*c = *r
	return t.base.RoundTrip(c)
}

// a copy that Clone or WithContext returns is the received request still

type cloned struct{ base http.RoundTripper }

func (t *cloned) RoundTrip(r *http.Request) (*http.Response, error) {
	c := r.Clone(r.Context())
	c.Header.Set("Authorization", "x")
	return t.base.RoundTrip(c)
}

type withContext struct{ base http.RoundTripper }

func (t *withContext) RoundTrip(r *http.Request) (*http.Response, error) {
	return t.base.RoundTrip(r.WithContext(context.Background()))
}

// ordinary code of a relay around the call that sends

// the headers are copied to the new request: it is one finding still, where the request is made
func headerCopiedQ(w http.ResponseWriter, r *http.Request) {
	out, _ := http.NewRequest("GET", "http://backend.internal"+r.URL.Path, nil)
	out.Header = r.Header.Clone()
	_, _ = http.DefaultClient.Do(out)
}

// the error of the relay is written to the response: the request was received, so there is no ssrf, and the text is xss
func errorWrittenX(w http.ResponseWriter, r *http.Request) {
	if _, err := http.DefaultTransport.RoundTrip(r); err != nil {
		w.Write([]byte(err.Error()))
	}
}

// what a recorder holds and what a copy of the headers holds is followed

// the write is a sink of its own, and the command line is one only where what was written is read back
func recorderC(w http.ResponseWriter, r *http.Request) {
	rec := httptest.NewRecorder()
	var rw http.ResponseWriter = rec
	rw.Write([]byte(r.FormValue("v")))
	_ = exec.Command("sh", "-c", rec.Body.String()).Run()
}

func clonedHeaderX(w http.ResponseWriter, r *http.Request) {
	h := r.Header.Clone()
	w.Write([]byte(h.Get("X-Name")))
}

// a fixed host written over a value from outside

func takenThenFixedQ(w http.ResponseWriter, r *http.Request) {
	out, _ := http.NewRequest("GET", "http://a.example/", nil)
	out.URL = r.URL
	out.URL.Host = "a.example"
	_, _ = http.DefaultClient.Do(out)
}

func copiedThenFixedQ(w http.ResponseWriter, r *http.Request) {
	u := *r.URL
	u.Host = "a.example"
	_, _ = http.DefaultClient.Do(&http.Request{URL: &u})
}

func writtenThenFixedQ(w http.ResponseWriter, r *http.Request) {
	r.URL.Host = r.Header.Get("X-Backend")
	r.URL.Host = "a.example"
	_, _ = http.DefaultClient.Do(r)
}

func main() {
	for _, h := range []http.HandlerFunc{doQ, transportQ, roundTripperQ, parsedQ, forwardQ, rewriteQ, header, relay, relayHelper,
		takenThenFixedQ, copiedThenFixedQ, writtenThenFixedQ,
		headerCopiedQ, errorWrittenX, recorderC, clonedHeaderX} {
		http.Handle("/", h)
	}
	for _, h := range []http.Handler{directorQ, fixedDirector, joinDirector, resolveDirector, setURL, single, notSent(single)} {
		http.Handle("/p", h)
	}
	for _, t := range []http.RoundTripper{&wrapper{}, &shallow{}, &cloned{}, &withContext{}} {
		_, _ = (&http.Client{Transport: t}).Get("http://a.example/")
	}
}
