// Package request_rewritten is a cell of the zoo.
//
// @cell(F/net-http/request-rewritten)
// @shape: a value goes into URL.Host of a request after it was made: of a request that (http.RoundTripper).RoundTrip then sends, and of the request that a Director or a Rewrite of httputil.ReverseProxy changes. The transport of mark makes no connection and records the URL
// @property: a host written into a request is reported as SSRF where the request is sent, or in the Director or Rewrite that writes it; a header is not
package request_rewritten

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"

	"zoo/mark"
)

func init() {
	mark.Case("F/net-http/request-rewritten/vuln", vuln)
	mark.Case("F/net-http/request-rewritten/vuln2", vuln2)
	mark.Case("F/net-http/request-rewritten/vuln3", vuln3)
	mark.Case("F/net-http/request-rewritten/fixed", fixed)
	mark.Case("F/net-http/request-rewritten/decoy", decoy)
}

func request() *http.Request {
	r, _ := http.NewRequest("GET", "http://example.invalid/", nil)
	return r
}

func vuln() { // @vuln
	var rt http.RoundTripper = mark.Transport{}
	v := mark.Src("net-http-request-rewritten-vuln") // @source(net-http-request-rewritten-vuln)
	r := request()
	r.URL.Host = v
	rt.RoundTrip(r) // @sink(net-http-request-rewritten-vuln)
}

func vuln2() { // @vuln
	v := mark.Src("net-http-director-vuln")                                                                                                                // @source(net-http-director-vuln)
	(&httputil.ReverseProxy{Transport: mark.Transport{}, Director: func(r *http.Request) { r.URL.Host = v }}).ServeHTTP(httptest.NewRecorder(), request()) // @sink(net-http-director-vuln)
}

func vuln3() { // @vuln
	v := mark.Src("net-http-rewrite-vuln")                                                                                                                             // @source(net-http-rewrite-vuln)
	(&httputil.ReverseProxy{Transport: mark.Transport{}, Rewrite: func(p *httputil.ProxyRequest) { p.Out.URL.Host = v }}).ServeHTTP(httptest.NewRecorder(), request()) // @sink(net-http-rewrite-vuln)
}

func fixed() { // @fixed
	var rt http.RoundTripper = mark.Transport{}
	v := mark.CleanURL(mark.CleanPath(mark.CleanHTML(mark.CleanSQL(mark.CleanCmd(mark.Src("net-http-request-rewritten-fixed"))))))
	r := request()
	r.URL.Host = v
	rt.RoundTrip(r) // @sink(none)
}

func decoy() { // @decoy
	var rt http.RoundTripper = mark.Transport{}
	v := mark.Src("net-http-request-rewritten-decoy") // @source(net-http-request-rewritten-decoy)
	r := request()
	r.Header.Set("X", v)
	r.Header = r.Header.Clone()
	rt.RoundTrip(r) // @sink(none) @nosink(net-http-request-rewritten-decoy)
	mark.SinkSQL(v) // @sink(net-http-request-rewritten-decoy)
}
