// Package fixedurl: where the constant beginning of a string fixes the host of the URL that net/url or net/http makes
// from it, the Host and the Scheme of the URL hold nothing of the rest of the string; the path and the query do.
package fixedurl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"example.com/cases/lib"
)

func newRequestFixed() {
	v := lib.Source() // @source(newRequestFixed)
	q, _ := http.NewRequest("GET", "http://a/"+url.PathEscape(v), nil)
	http.DefaultClient.Do(q) // @sink(none)
}

func newRequestSprintf() {
	v := lib.Source() // @source(newRequestSprintf)
	q, _ := http.NewRequest("GET", fmt.Sprintf("http://a/%s", v), nil)
	http.DefaultClient.Do(q) // @sink(none)
}

// The cases below send the host that they read out of the request the call made, in another request: where the request
// itself is sent as it was made, only the finding of the call that made it is reported.
func newRequestHost() {
	v := lib.Source()                                                     // @source(newRequestHost)
	q, _ := http.NewRequest("GET", "http://"+v+"/x", nil)                 // @sink(newRequestHost)
	http.DefaultClient.Do(&http.Request{URL: &url.URL{Host: q.URL.Host}}) // @sink(newRequestHost)
}

func newRequestWhole() {
	v := lib.Source()                                                     // @source(newRequestWhole)
	q, _ := http.NewRequest("GET", v, nil)                                // @sink(newRequestWhole)
	http.DefaultClient.Do(&http.Request{URL: &url.URL{Host: q.URL.Host}}) // @sink(newRequestWhole)
}

func newRequestOpenHost() {
	v := lib.Source()                                                     // @source(newRequestOpenHost)
	q, _ := http.NewRequest("GET", "http://a"+v, nil)                     // @sink(newRequestOpenHost)
	http.DefaultClient.Do(&http.Request{URL: &url.URL{Host: q.URL.Host}}) // @sink(newRequestOpenHost)
}

func newRequestOpenSprintf() {
	v := lib.Source()                                                     // @source(newRequestOpenSprintf)
	q, _ := http.NewRequest("GET", fmt.Sprintf("%s/x", v), nil)           // @sink(newRequestOpenSprintf)
	http.DefaultClient.Do(&http.Request{URL: &url.URL{Host: q.URL.Host}}) // @sink(newRequestOpenSprintf)
}

func withContext() {
	v := lib.Source() // @source(withContext)
	q, _ := http.NewRequestWithContext(context.Background(), "GET", "http://a/"+v, nil)
	http.DefaultClient.Do(q) // @sink(none)
}

func parseFixed() {
	v := lib.Source() // @source(parseFixed)
	q, _ := http.NewRequest("GET", "http://a", nil)
	q.URL, _ = url.Parse("http://a/" + v)
	http.DefaultClient.Do(q) // @sink(none)
}

func parseRequestURIFixed() {
	v := lib.Source() // @source(parseRequestURIFixed)
	q, _ := http.NewRequest("GET", "http://a", nil)
	q.URL, _ = url.ParseRequestURI("http://a/?q=" + v)
	http.DefaultClient.Do(q) // @sink(none)
}

func urlParseFixed() {
	v := lib.Source() // @source(urlParseFixed)
	q, _ := http.NewRequest("GET", "http://a", nil)
	base, _ := url.Parse("http://b/")
	q.URL, _ = base.Parse("http://a/" + v)
	http.DefaultClient.Do(q) // @sink(none)
}

func parseHost() {
	v := lib.Source() // @source(parseHost)
	q, _ := http.NewRequest("GET", "http://a", nil)
	q.URL, _ = url.Parse("http://" + v + "/x")
	http.DefaultClient.Do(q) // @sink(parseHost)
}

func parseWhole() {
	v := lib.Source() // @source(parseWhole)
	q, _ := http.NewRequest("GET", "http://a", nil)
	q.URL, _ = url.Parse(v)
	http.DefaultClient.Do(q) // @sink(parseWhole)
}

func parseOpenHost() {
	v := lib.Source() // @source(parseOpenHost)
	q, _ := http.NewRequest("GET", "http://a", nil)
	q.URL, _ = url.Parse("http://a" + v)
	http.DefaultClient.Do(q) // @sink(parseOpenHost)
}

func urlParseRelative() {
	v := lib.Source() // @source(urlParseRelative)
	q, _ := http.NewRequest("GET", "http://a", nil)
	q.URL, _ = q.URL.Parse("//" + v)
	http.DefaultClient.Do(q) // @sink(urlParseRelative)
}

func literal() {
	v := lib.Source() // @source(literal)
	u, _ := url.Parse("http://a/" + v)
	http.DefaultClient.Do(&http.Request{Method: "GET", URL: u}) // @sink(none)
}

func pathToHost() {
	v := lib.Source() // @source(pathToHost)
	u, _ := url.Parse("http://a/" + v)
	q, _ := http.NewRequest("GET", "http://a", nil)
	q.URL.Host = u.Path
	http.DefaultClient.Do(q) // @sink(pathToHost)
}

func parsedHost() {
	v := lib.Source() // @source(parsedHost)
	u, _ := url.Parse("http://a/" + v)
	lib.Sink(u.Host) // @sink(none)
}

func parsedScheme() {
	v := lib.Source() // @source(parsedScheme)
	u, _ := url.Parse("http://a/" + v)
	lib.Sink(u.Scheme) // @sink(none)
}

func parsedPath() {
	v := lib.Source() // @source(parsedPath)
	u, _ := url.Parse("http://a/" + v)
	lib.Sink(u.Path) // @sink(parsedPath)
}

func parsedQuery() {
	v := lib.Source() // @source(parsedQuery)
	u, _ := url.Parse("http://a/?" + v)
	lib.Sink(u.RawQuery) // @sink(parsedQuery)
}

func parsedString() {
	v := lib.Source() // @source(parsedString)
	u, _ := url.Parse("http://a/" + v)
	lib.Sink(u.String()) // @sink(parsedString)
}

func requestHost() {
	v := lib.Source() // @source(requestHost)
	q, _ := http.NewRequest("GET", "http://a/"+v, nil)
	lib.Sink(q.Host) // @sink(none)
}

func requestURLHost() {
	v := lib.Source() // @source(requestURLHost)
	q, _ := http.NewRequest("GET", "http://a/"+v, nil)
	lib.Sink(q.URL.Host) // @sink(none)
}

func requestPath() {
	v := lib.Source() // @source(requestPath)
	q, _ := http.NewRequest("GET", "http://a/"+v, nil)
	lib.Sink(q.URL.Path) // @sink(requestPath)
}

func requestURLString() {
	v := lib.Source() // @source(requestURLString)
	q, _ := http.NewRequest("GET", "http://a/"+v, nil)
	lib.Sink(q.URL.String()) // @sink(requestURLString)
}

func requestLoadedPath() {
	v := lib.Source() // @source(requestLoadedPath)
	q, _ := http.NewRequest("GET", "http://a/"+v, nil)
	u := q.URL
	lib.Sink(u.Path) // @sink(requestLoadedPath)
}

func requestCopiedPath() {
	v := lib.Source() // @source(requestCopiedPath)
	q, _ := http.NewRequest("GET", "http://a/"+v, nil)
	u := *q.URL
	lib.Sink(u.Path) // @sink(requestCopiedPath)
}

func parseError() {
	v := lib.Source() // @source(parseError)
	_, err := url.Parse("http://a/" + v)
	lib.Sink(err.Error()) // @sink(parseError)
}
