// Package urlstring: the text of a URL (String) keeps apart what comes from its path and query, which cannot name the
// destination of a request, from what comes from its scheme, user and host (taint/urlstring.go).
package urlstring

import (
	"database/sql"
	"net/http"
	"net/url"
	"os"
	"strings"

	"example.com/cases/lib"
)

var db *sql.DB

// forward is a redirect of the project's own, a sink of the redirect.yaml beside this file.
func forward(string) {}

func fixedPath() {
	v := lib.Source() // @source(fixedPath)
	u, _ := url.Parse("https://api.example.com")
	u.Path += v
	http.Get(u.String()) // @sink(none)
}

func configPath() {
	v := lib.Source() // @source(configPath)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path += v
	q, _ := http.NewRequest("GET", u.String(), nil) // @sink(none)
	http.DefaultClient.Do(q)
}

func configQuery() {
	v := lib.Source() // @source(configQuery)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.RawQuery = v
	http.Get(u.String()) // @sink(none)
}

func configFragment() {
	v := lib.Source() // @source(configFragment)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Fragment = v
	http.Get(u.String()) // @sink(none)
}

func closure() {
	v := lib.Source() // @source(closure)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path += v
	func() { http.Get(u.String()) }() // @sink(none)
}

func get(u *url.URL) { http.Get(u.String()) } // @sink(wholeCallee)

func callee() {
	v := lib.Source() // @source(callee)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path += v
	get(u)
}

func litHost() {
	v := lib.Source() // @source(litHost)
	u := &url.URL{Scheme: "https", Host: "a", Path: v}
	http.Get(u.String()) // @sink(none)
}

func valHostLater() {
	v := lib.Source() // @source(valHostLater)
	u := url.URL{Scheme: "https"}
	u.Host = "a"
	u.Path = v
	http.Get(u.String()) // @sink(none)
}

func hostPart() {
	v := lib.Source() // @source(hostPart)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Host = v
	http.Get(u.String()) // @sink(hostPart)
}

func userPart() {
	v := lib.Source() // @source(userPart)
	u := &url.URL{Scheme: "http", User: url.User(v), Host: "a"}
	http.Get(u.String()) // @sink(userPart)
}

func opaquePart() {
	v := lib.Source() // @source(opaquePart)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Opaque = v
	http.Get(u.String()) // @sink(opaquePart)
}

func schemePart() {
	v := lib.Source() // @source(schemePart)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Scheme = v
	http.Get(u.String()) // @sink(schemePart)
}

func whole() {
	v := lib.Source() // @source(whole)
	u, _ := url.Parse(v)
	http.Get(u.String()) // @sink(whole)
}

func wholeThenPath() {
	v := lib.Source() // @source(wholeThenPath)
	u, _ := url.Parse(v)
	u.Path = "/x"
	http.Get(u.String()) // @sink(wholeThenPath)
}

func wholeCallee() {
	v := lib.Source() // @source(wholeCallee)
	u, _ := url.Parse(v)
	get(u)
}

func doubleSlashRedirect() {
	v := lib.Source() // @source(doubleSlashRedirect)
	u := &url.URL{Path: "//" + v}
	http.Redirect(nil, nil, u.String(), 302) // @sink(doubleSlashRedirect)
}

func relativeRedirect() {
	v := lib.Source() // @source(relativeRedirect)
	u, _ := url.Parse("/login")
	u.Path = v
	http.Redirect(nil, nil, u.String(), 302) // @sink(relativeRedirect)
}

func userRedirectRule() {
	v := lib.Source() // @source(userRedirectRule)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	forward(u.String()) // @sink(userRedirectRule)
}

func hostlessLiteral() {
	v := lib.Source() // @source(hostlessLiteral)
	u := &url.URL{Scheme: "https", Path: v}
	http.Get(u.String()) // @sink(hostlessLiteral)
}

func hostlessValue() {
	v := lib.Source() // @source(hostlessValue)
	u := url.URL{Scheme: "https"}
	u.Path = v
	http.Get(u.String()) // @sink(hostlessValue)
}

func hostlessZero() {
	v := lib.Source() // @source(hostlessZero)
	var u url.URL
	u.Scheme = "https"
	u.Path = v
	http.Get(u.String()) // @sink(hostlessZero)
}

func hostlessNew() {
	v := lib.Source() // @source(hostlessNew)
	u := new(url.URL)
	u.Scheme = "https"
	u.Path = v
	http.Get(u.String()) // @sink(hostlessNew)
}

func hostlessOnOnePath(c bool) {
	v := lib.Source() // @source(hostlessOnOnePath)
	u := &url.URL{Scheme: "https", Path: v}
	if c {
		u, _ = url.Parse("https://a/")
	}
	http.Get(u.String()) // @sink(hostlessOnOnePath)
}

func hostlessEmptyHost() {
	v := lib.Source() // @source(hostlessEmptyHost)
	u := &url.URL{Scheme: "https", Host: "", Path: v}
	http.Get(u.String()) // @sink(hostlessEmptyHost)
}

func hostlessHostOnOnePath(c bool) {
	v := lib.Source() // @source(hostlessHostOnOnePath)
	u := &url.URL{Scheme: "https", Path: v}
	if c {
		u.Host = "a"
	}
	http.Get(u.String()) // @sink(hostlessHostOnOnePath)
}

func hostlessHostAfter() {
	v := lib.Source() // @source(hostlessHostAfter)
	u := &url.URL{Scheme: "https", Path: v}
	http.Get(u.String()) // @sink(hostlessHostAfter)
	u.Host = "a"
}

func hostBeforeBranch(c bool) {
	v := lib.Source() // @source(hostBeforeBranch)
	u := url.URL{Scheme: "https"}
	if c {
		u.Scheme = "http"
	}
	u.Host = "a"
	u.Path = v
	if c {
		http.Get(u.String()) // @sink(none)
	}
}

func hostOnOneWayThere(c bool) {
	v := lib.Source() // @source(hostOnOneWayThere)
	var u *url.URL
	if c {
		u = &url.URL{Scheme: "https", Host: "a"}
	} else {
		u, _ = url.Parse(os.Getenv("BASE"))
	}
	u.Path = v
	http.Get(u.String()) // @sink(none)
}

func hostlessHostCleared(c bool) {
	v := lib.Source() // @source(hostlessHostCleared)
	u := &url.URL{Scheme: "https", Host: "a"}
	if c {
		u.Host = ""
	}
	u.Path = v
	http.Get(u.String()) // @sink(hostlessHostCleared)
}

func suffixThenSink() {
	v := lib.Source() // @source(suffixThenSink)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	s := u.String()
	http.Get(s + "/x") // @sink(none)
}

func sliced() {
	v := lib.Source() // @source(sliced)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	s := u.String()
	http.Get(s[len(os.Getenv("BASE")):]) // @sink(sliced)
}

func trimmed() {
	v := lib.Source() // @source(trimmed)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	http.Get(strings.TrimPrefix(u.String(), os.Getenv("BASE"))) // @sink(trimmed)
}

func cutAfter() {
	v := lib.Source() // @source(cutAfter)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.RawQuery = v
	_, rest, _ := strings.Cut(u.String(), "?")
	http.Get(rest) // @sink(cutAfter)
}

func split() {
	v := lib.Source() // @source(split)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.RawQuery = v
	http.Get(strings.Split(u.String(), "?")[1]) // @sink(split)
}

func tail(s string) { http.Get(s[8:]) } // @sink(givenAway)

func givenAway() {
	v := lib.Source() // @source(givenAway)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	tail(u.String())
}

func urlText(v string) string {
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	return u.String()
}

func returned() {
	v := lib.Source()        // @source(returned)
	http.Get(urlText(v)[8:]) // @sink(returned)
}

func prefixed() {
	v := lib.Source() // @source(prefixed)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	http.Get("//" + u.String()) // @sink(prefixed)
}

func hostlessReplacedOnOnePath(c bool) {
	v := lib.Source() // @source(hostlessReplacedOnOnePath)
	var u url.URL
	if c {
		p, _ := url.Parse(os.Getenv("BASE"))
		u = *p
	}
	u.Scheme = "http"
	u.Path = v
	http.Get(u.String()) // @sink(hostlessReplacedOnOnePath)
}

func hostlessOverwritten() {
	v := lib.Source() // @source(hostlessOverwritten)
	u := &url.URL{Scheme: "http", Host: "a"}
	*u = url.URL{Scheme: "http"}
	u.Path = v
	http.Get(u.String()) // @sink(hostlessOverwritten)
}

type holder struct{ u url.URL }

func hostlessInStruct() {
	v := lib.Source() // @source(hostlessInStruct)
	var h holder
	h.u.Scheme = "http"
	h.u.Path = v
	http.Get(h.u.String()) // @sink(hostlessInStruct)
}

func hostlessInSlice() {
	v := lib.Source() // @source(hostlessInSlice)
	us := []url.URL{{Scheme: "http", Path: v}}
	for i := range us {
		http.Get(us[i].String()) // @sink(hostlessInSlice)
	}
}

func hostlessEmptyOnOnePath(c bool) {
	v := lib.Source() // @source(hostlessEmptyOnOnePath)
	h := ""
	if c {
		h = "a"
	}
	u := &url.URL{Scheme: "http", Host: h, Path: v}
	http.Get(u.String()) // @sink(hostlessEmptyOnOnePath)
}

var base, _ = url.Parse(os.Getenv("BASE"))

func packageURL() {
	v := lib.Source() // @source(packageURL)
	u := *base
	u.Path = v
	http.Get(u.String()) // @sink(none)
}

type client struct{ base *url.URL }

func (c *client) get(v string) {
	u := *c.base
	u.Path = v
	http.Get(u.String()) // @sink(none)
}

func fieldURL() {
	v := lib.Source() // @source(fieldURL)
	b, _ := url.Parse(os.Getenv("BASE"))
	(&client{base: b}).get(v)
}

func capturedVariable() {
	v := lib.Source() // @source(capturedVariable)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path = v
	func() { u.Fragment = "" }()
	http.Get(u.String()) // @sink(none)
}

func (c *client) overwritten(p *url.URL, v string) {
	*p = url.URL{Scheme: "http", Path: v}
	http.Get(p.String()) // @sink(hostlessThroughParameter)
}

func hostlessThroughParameter() {
	v := lib.Source() // @source(hostlessThroughParameter)
	b, _ := url.Parse(os.Getenv("BASE"))
	(&client{}).overwritten(b, v)
}

func (c *client) replaced(v string) {
	c.base = &url.URL{Scheme: "http", Path: v}
	http.Get(c.base.String()) // @sink(hostlessInField)
}

func hostlessInField() {
	v := lib.Source() // @source(hostlessInField)
	(&client{}).replaced(v)
}

func hostlessInMap(m map[string]*url.URL) {
	v := lib.Source() // @source(hostlessInMap)
	m["a"] = &url.URL{Scheme: "http", Path: v}
	http.Get(m["a"].String()) // @sink(hostlessInMap)
}

func hostlessThroughMerged(c bool) {
	v := lib.Source() // @source(hostlessThroughMerged)
	u := &url.URL{Scheme: "http", Host: "a"}
	p := u
	if c {
		p, _ = url.Parse(os.Getenv("BASE"))
	}
	*p = url.URL{Scheme: "http", Path: v}
	http.Get(u.String()) // @sink(hostlessThroughMerged)
}

func hostlessCopiedBefore() {
	v := lib.Source() // @source(hostlessCopiedBefore)
	a := url.URL{Scheme: "http", Path: v}
	b := a
	a.Host = "x"
	http.Get(b.String()) // @sink(hostlessCopiedBefore)
}

func copiedAfter() {
	v := lib.Source() // @source(copiedAfter)
	a := url.URL{Scheme: "http", Path: v}
	a.Host = "x"
	b := a
	http.Get(b.String()) // @sink(none)
}

func hostlessReceived() {
	v := lib.Source() // @source(hostlessReceived)
	ch := make(chan *url.URL, 1)
	ch <- &url.URL{Scheme: "http", Path: v}
	http.Get((<-ch).String()) // @sink(hostlessReceived)
}

func hostlessSent(ch chan *url.URL) {
	v := lib.Source() // @source(hostlessSent)
	ch <- &url.URL{Scheme: "http", Path: v}
	http.Get((<-ch).String()) // @sink(hostlessSent)
}

func receivedFromElsewhere(ch chan *url.URL) {
	v := lib.Source() // @source(receivedFromElsewhere)
	u := <-ch
	u.Path = v
	http.Get(u.String()) // @sink(none)
}

func hostlessFilledByClosure() {
	v := lib.Source() // @source(hostlessFilledByClosure)
	ch := make(chan *url.URL, 1)
	func() { ch <- &url.URL{Scheme: "http"} }()
	u := <-ch
	u.Path = v
	http.Get(u.String()) // @sink(hostlessFilledByClosure)
}

func hostlessRangedOver() {
	v := lib.Source() // @source(hostlessRangedOver)
	m := map[string]*url.URL{}
	func() { m["a"] = &url.URL{Scheme: "http"} }()
	for _, u := range m {
		u.Path = v
		http.Get(u.String()) // @sink(hostlessRangedOver)
	}
}

func otherRule() {
	v := lib.Source() // @source(otherRule)
	u, _ := url.Parse(os.Getenv("BASE"))
	u.Path += v
	db.Query(u.String()) // @sink(otherRule)
}
