// Package client_do_error is a cell of the zoo.
//
// @cell(F/net-http/client-do-error)
// @shape: a value goes into a field of the URL of a request made by http.NewRequest (the whole URL text is not one that NewRequest would parse), (*http.Client).Do fails and the text of its error goes to a sink. The scheme of the URL is one that the transport of net/http does not know, so no connection is made
// @property: the URL of the request comes out of the error of Do; a header and the body of the request do not
package client_do_error

import (
	"net/http"
	"strings"

	"zoo/mark"
)

func init() {
	mark.Case("F/net-http/client-do-error/vuln", vuln)
	mark.Case("F/net-http/client-do-error/fixed", fixed)
	mark.Case("F/net-http/client-do-error/decoy", decoy)
}

func vuln() { // @vuln
	c := &http.Client{Transport: &http.Transport{}} // not the default one, which other cells replace
	v := mark.Src("net-http-client-do-error-vuln")  // @source(net-http-client-do-error-vuln)
	q, _ := http.NewRequest("GET", "zoo://example.invalid/", nil)
	q.URL.RawQuery = v
	_, err := c.Do(q)
	mark.SinkHTML(err.Error()) // @sink(net-http-client-do-error-vuln)
}

func fixed() { // @fixed
	c := &http.Client{Transport: &http.Transport{}} // not the default one, which other cells replace
	v := mark.CleanURL(mark.CleanPath(mark.CleanHTML(mark.CleanSQL(mark.CleanCmd(mark.Src("net-http-client-do-error-fixed"))))))
	q, _ := http.NewRequest("GET", "zoo://example.invalid/", nil)
	q.URL.RawQuery = v
	_, err := c.Do(q)
	mark.SinkHTML(err.Error()) // @sink(none)
}

func decoy() { // @decoy
	c := &http.Client{Transport: &http.Transport{}} // not the default one, which other cells replace
	v := mark.Src("net-http-client-do-error-decoy") // @source(net-http-client-do-error-decoy)
	q, _ := http.NewRequest("POST", "zoo://example.invalid/", strings.NewReader(v))
	q.Header.Set("X", v)
	_, err := c.Do(q)
	mark.SinkHTML(err.Error()) // @sink(none) @nosink(net-http-client-do-error-decoy)
	mark.SinkSQL(v)            // @sink(net-http-client-do-error-decoy)
}
