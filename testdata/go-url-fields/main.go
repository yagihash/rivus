// Package main holds a case for each way a URL of the standard library is joined, resolved, copied or read
// (go_url_fields_test.go). Each function calls one sink; one whose name ends in Q has a finding, one that does not has
// none. The sinks named after a field read that field alone.
package main

import (
	"context"
	"net/http"
	"net/url"
)

func get() string { return "" }

func whole(s string)         {}
func host(u *url.URL)        {}
func path(u *url.URL)        {}
func rawPath(u *url.URL)     {}
func user(u *url.URL)        {}
func opaque(u *url.URL)      {}
func rawQuery(u *url.URL)    {}
func fragment(u *url.URL)    {}
func rawFragment(u *url.URL) {}

func fixed() *url.URL { return &url.URL{Scheme: "https", Host: "fixed.example", Path: "/api"} }

func joinHost()       { host(fixed().JoinPath(get())) }
func joinPathQ()      { path(fixed().JoinPath(get())) }
func joinRawPathQ()   { rawPath(fixed().JoinPath(get())) }
func joinStringQ()    { whole(fixed().JoinPath(get()).String()) }
func joinHostname()   { whole(fixed().JoinPath(get()).Hostname()) }
func joinPort()       { whole(fixed().JoinPath(get()).Port()) }
func joinBaseHostQ()  { u := fixed(); u.Host = get(); host(u.JoinPath("x")) }
func joinBaseUserQ()  { u := fixed(); u.User = url.User(get()); user(u.JoinPath("x")) }
func joinBaseQueryQ() { u := fixed(); u.RawQuery = get(); rawQuery(u.JoinPath("x")) }
func joinBaseFragQ()  { u := fixed(); u.Fragment = get(); fragment(u.JoinPath("x")) }
func joinBaseOpaqQ()  { u := fixed(); u.Opaque = get(); opaque(u.JoinPath("x")) }
func joinBasePathQ()  { u := fixed(); u.Path = get(); path(u.JoinPath("x")) }
func joinEncodedQ()   { u := fixed(); u.RawPath = get(); path(u.JoinPath("x")) }
func joinDecodedQ()   { u := fixed(); u.Path = get(); rawPath(u.JoinPath("x")) }
func joinParsedQ()    { u, _ := url.Parse(get()); host(u.JoinPath("x")) }

// a reference that names a host takes it to the result
func refParsedQ()  { r, _ := url.Parse(get()); host(fixed().ResolveReference(r)) }
func refHostQ()    { host(fixed().ResolveReference(&url.URL{Host: get()})) }
func refPathHost() { host(fixed().ResolveReference(&url.URL{Path: get()})) }
func refPathQ()    { path(fixed().ResolveReference(&url.URL{Path: get()})) }
func refEncodedQ() { path(fixed().ResolveReference(&url.URL{RawPath: get()})) }
func refDecodedQ() { rawPath(fixed().ResolveReference(&url.URL{Path: get()})) }
func refStringQ()  { whole(fixed().ResolveReference(&url.URL{Path: get()}).String()) }
func refUserQ()    { user(fixed().ResolveReference(&url.URL{User: url.User(get())})) }
func refOpaqueQ()  { opaque(fixed().ResolveReference(&url.URL{Opaque: get()})) }
func refQueryQ()   { rawQuery(fixed().ResolveReference(&url.URL{RawQuery: get()})) }
func refFragQ()    { fragment(fixed().ResolveReference(&url.URL{Fragment: get()})) }
func refRawFragQ() { rawFragment(fixed().ResolveReference(&url.URL{RawFragment: get()})) }
func baseHostQ()   { u := fixed(); u.Host = get(); host(u.ResolveReference(&url.URL{Path: "x"})) }
func baseUserQ() {
	u := fixed()
	u.User = url.User(get())
	user(u.ResolveReference(&url.URL{Path: "x"}))
}
func baseOpaqueQ()  { u := fixed(); u.Opaque = get(); opaque(u.ResolveReference(&url.URL{})) }
func baseQueryQ()   { u := fixed(); u.RawQuery = get(); rawQuery(u.ResolveReference(&url.URL{})) }
func baseFragQ()    { u := fixed(); u.Fragment = get(); fragment(u.ResolveReference(&url.URL{})) }
func baseEncodedQ() { u := fixed(); u.RawPath = get(); path(u.ResolveReference(&url.URL{Path: "x"})) }

func baseDecodedQ() { u := fixed(); u.Path = get(); rawPath(u.ResolveReference(&url.URL{Path: "x"})) }

func hostnameQ()      { u := fixed(); u.Host = get(); whole(u.Hostname()) }
func hostnameOfPath() { u := fixed(); u.Path = get(); whole(u.Hostname()) }

func request() *http.Request {
	r, _ := http.NewRequest("GET", "https://fixed.example/", nil)
	return r
}

func cloneHostQ() { r := request(); r.URL.Host = get(); host(r.Clone(context.Background()).URL) }
func cloneUserQ() {
	r := request()
	r.URL.User = url.User(get())
	user(r.Clone(context.Background()).URL)
}
func clonePath()  { r := request(); r.URL.Path = get(); host(r.Clone(context.Background()).URL) }
func clonePathQ() { r := request(); r.URL.Path = get(); path(r.Clone(context.Background()).URL) }
func ctxHostQ()   { r := request(); r.URL.Host = get(); host(r.WithContext(context.Background()).URL) }
func ctxPath()    { r := request(); r.URL.Path = get(); host(r.WithContext(context.Background()).URL) }
func ctxPathQ()   { r := request(); r.URL.Path = get(); path(r.WithContext(context.Background()).URL) }

// Through a function of the program, and with the arguments given as a slice. A kept shape does not tell the field of what a
// parameter holds: helperResolveHostQ and the functions named Unsure are reported (field_imprecision).
func join(u *url.URL, p string) *url.URL    { return u.JoinPath(p) }
func resolve(u *url.URL, p string) *url.URL { return u.ResolveReference(&url.URL{Path: p}) }

func helperJoinHost()     { host(join(fixed(), get())) }
func helperJoinPathQ()    { path(join(fixed(), get())) }
func helperResolveHostQ() { host(resolve(fixed(), get())) }
func helperResolvePathQ() { path(resolve(fixed(), get())) }
func spreadJoinHost()     { host(fixed().JoinPath([]string{get()}...)) }
func spreadJoinPathQ()    { path(fixed().JoinPath([]string{get()}...)) }

// what the caller wrote to a field is in the field of the copy a helper makes, at any depth
func twice(u *url.URL) *url.URL          { return join(join(u, "a"), "b") }
func against(u, r *url.URL) *url.URL     { return u.ResolveReference(r) }
func dup(r *http.Request) *http.Request  { return r.Clone(context.Background()) }
func with(r *http.Request) *http.Request { return dup(r).WithContext(context.Background()) }
func hostOf(u *url.URL) string           { return u.Hostname() }
func requestHostQ(r *http.Request)       { host(with(r).URL) }

type joiner interface{ JoinPath(...string) *url.URL }

func callerJoinHostQ()        { u := fixed(); u.Host = get(); host(join(u, "x")) }
func callerTwiceHostQ()       { u := fixed(); u.Host = get(); host(twice(u)) }
func callerTwiceHostUnsureQ() { u := fixed(); u.Path = get(); host(twice(u)) }
func callerTwicePathQ()       { u := fixed(); u.Path = get(); path(twice(u)) }
func callerRefHostQ()         { u := fixed(); u.Host = get(); host(against(fixed(), u)) }
func callerBaseHostQ()        { u := fixed(); u.Host = get(); host(against(u, &url.URL{})) }
func callerParsedQ()          { u, _ := url.Parse(get()); host(twice(u)) }
func callerHostnameQ()        { u := fixed(); u.Host = get(); whole(hostOf(u)) }
func callerHostname()         { u := fixed(); u.Path = get(); whole(hostOf(u)) }
func callerCloneHostQ()       { r := request(); r.URL.Host = get(); host(with(r).URL) }
func callerClonePathUnsureQ() { r := request(); r.URL.Path = get(); host(with(r).URL) }
func callerClonePathQ()       { r := request(); r.URL.Path = get(); path(with(r).URL) }
func innerHost()              { r := request(); r.URL.Host = get(); requestHostQ(r) }
func callerIfaceHostQ()       { u := fixed(); u.Host = get(); var j joiner = u; host(j.JoinPath("x")) }
func callerStructHostQ() {
	s := struct{ u *url.URL }{fixed()}
	s.u.Host = get()
	host(s.u.JoinPath("x"))
}

// what a context holds goes with the copy
func ctxValueQ() {
	ctx := context.WithValue(context.Background(), "k", get())
	v, _ := request().WithContext(ctx).Context().Value("k").(string)
	whole(v)
}

func main() {}
