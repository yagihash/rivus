// The fixed cases of empty_when_received (received_url_test.go): a received request handed on as it is usually has no
// host in its URL, so a sink of arg0.URL.Host gives a note at its call, not a finding. Each case is one handler and its
// own helpers, named "<case>" or "<case>_<helper>": a case whose name ends in Q has a finding, one that does not has a
// note.
package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
)

// handed on as it is

func relay(w http.ResponseWriter, r *http.Request) {
	r.RequestURI = ""
	_, _ = http.DefaultClient.Do(r)
}

func helper(w http.ResponseWriter, r *http.Request)       { helper_send(r) }
func helper_send(q *http.Request)                         { _, _ = http.DefaultClient.Do(q) }
func helper_again(w http.ResponseWriter, r *http.Request) { helper_send(r) }
func deeper(w http.ResponseWriter, r *http.Request)       { deeper_one(r) }
func deeper_one(q *http.Request)                          { deeper_two(q) }
func deeper_two(q *http.Request)                          { _, _ = http.DefaultClient.Do(q) }
func same(w http.ResponseWriter, r *http.Request)         { _, _ = http.DefaultClient.Do(same_get(r)) }
func same_get(q *http.Request) *http.Request              { return q }

func tripper(w http.ResponseWriter, r *http.Request) { _, _ = http.DefaultTransport.RoundTrip(r) }

func transport(w http.ResponseWriter, r *http.Request) { _, _ = (&http.Transport{}).RoundTrip(r) }

func header(w http.ResponseWriter, r *http.Request) {
	r.Header.Set("X-Forwarded-Host", r.Host)
	_, _ = http.DefaultClient.Do(r)
}

func path(w http.ResponseWriter, r *http.Request) {
	r.URL.Path = r.FormValue("p")
	_, _ = http.DefaultClient.Do(r)
}

func copied(w http.ResponseWriter, r *http.Request) {
	q := *r
	_, _ = http.DefaultClient.Do(&q)
}

// the error of Do quotes the URL: the whole received value cannot say what its URL holds, and the hop says so
func errorTextQ(w http.ResponseWriter, r *http.Request) {
	_, err := http.DefaultClient.Do(r)
	_, _ = w.Write([]byte(err.Error()))
}

// written, read or built anew

func rewriteQ(w http.ResponseWriter, r *http.Request) {
	r.URL.Host = r.Host
	_, _ = http.DefaultClient.Do(r)
}

func callerWritesQ(w http.ResponseWriter, r *http.Request) {
	r.URL.Host = r.Header.Get("X-Backend")
	callerWritesQ_send(r)
}
func callerWritesQ_send(q *http.Request) { _, _ = http.DefaultClient.Do(q) }

func helperWritesQ(w http.ResponseWriter, r *http.Request) {
	helperWritesQ_write(r)
	_, _ = http.DefaultClient.Do(r)
}
func helperWritesQ_write(q *http.Request) { q.URL.Host = q.Header.Get("X-Backend") }

func parsedQ(w http.ResponseWriter, r *http.Request) {
	r.URL, _ = url.Parse(r.Header.Get("X-Backend"))
	_, _ = http.DefaultClient.Do(r)
}

func wholeURLQ(w http.ResponseWriter, r *http.Request) {
	u := &url.URL{Host: r.Host}
	*r.URL = *u
	_, _ = http.DefaultClient.Do(r)
}

func pointerQ(w http.ResponseWriter, r *http.Request) {
	p := &r.URL.Host
	*p = r.Header.Get("X-Backend")
	_, _ = http.DefaultClient.Do(r)
}

func bodyQ(w http.ResponseWriter, r *http.Request) {
	q, _ := http.ReadRequest(bufio.NewReader(r.Body))
	_, _ = http.DefaultClient.Do(q)
}

func forwardQ(w http.ResponseWriter, r *http.Request) {
	out, _ := http.NewRequest("GET", "http://backend.invalid", nil)
	out.URL = r.URL
	_, _ = http.DefaultClient.Do(out)
}

func dialQ(w http.ResponseWriter, r *http.Request) {
	_, _ = net.Dial("tcp", r.URL.Host)
}

func clonedQ(w http.ResponseWriter, r *http.Request) {
	r.URL.Host = r.Host
	q := r.Clone(context.Background())
	_, _ = http.DefaultClient.Do(q)
}

var (
	hook  func(*http.Request)
	build func(*http.Request) *http.Request
)

// what a function that is not read makes of the request is not the request as it was received
func builtQ(w http.ResponseWriter, r *http.Request) { _, _ = http.DefaultClient.Do(build(r)) }

// a copy of the request (Clone, WithContext) is the received request

func withContext(w http.ResponseWriter, r *http.Request) {
	_, _ = http.DefaultClient.Do(r.WithContext(context.Background()))
}

func clone(w http.ResponseWriter, r *http.Request) {
	_, _ = http.DefaultClient.Do(r.Clone(r.Context()))
}

type auth struct{ base http.RoundTripper }

func (a *auth) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer token")
	return a.base.RoundTrip(req)
}

func authed(w http.ResponseWriter, r *http.Request) {
	_, _ = (&http.Client{Transport: &auth{http.DefaultTransport}}).Do(r)
}

func cloner(w http.ResponseWriter, r *http.Request) { _, _ = http.DefaultClient.Do(cloner_copy(r)) }
func cloner_copy(q *http.Request) *http.Request {
	return q.WithContext(context.WithValue(q.Context(), key{}, "v"))
}

type key struct{}

// a value from outside in the context leaves the request as it was
func valued(w http.ResponseWriter, r *http.Request) {
	ctx := context.WithValue(r.Context(), key{}, r.Header.Get("X-User"))
	_, _ = http.DefaultClient.Do(r.WithContext(ctx))
}

// and one of another source in the context is reported, beside the note of the request
func otherValueQ(w http.ResponseWriter, r *http.Request) { otherValueQ_send(r, nil) }
func otherValueQ_send(r *http.Request, s *SearchRequest) {
	ctx := context.WithValue(r.Context(), key{}, s.Query)
	_, _ = http.DefaultClient.Do(r.WithContext(ctx))
}

func clonedWriteQ(w http.ResponseWriter, r *http.Request) {
	q := r.Clone(r.Context())
	q.URL.Host = r.Header.Get("X-Backend")
	_, _ = http.DefaultClient.Do(q)
}

func contextWriteQ(w http.ResponseWriter, r *http.Request) {
	q := r.WithContext(r.Context())
	q.URL.Host = r.Header.Get("X-Backend")
	_, _ = http.DefaultClient.Do(q)
}

func clonedUnreadQ(w http.ResponseWriter, r *http.Request) {
	q := r.Clone(r.Context())
	hook(q)
	_, _ = http.DefaultClient.Do(q)
}

func contextUnreadQ(w http.ResponseWriter, r *http.Request) {
	q := r.WithContext(context.Background())
	hook(q)
	_, _ = http.DefaultClient.Do(q)
}

type holder struct{ last *http.Request }

var held holder

func stored(w http.ResponseWriter, r *http.Request) {
	held.last = r
	_, _ = http.DefaultClient.Do(held.last)
}

func captured(w http.ResponseWriter, r *http.Request) {
	func() { _, _ = http.DefaultClient.Do(r) }()
}

func urlFieldQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X", "")
	u := r.URL
	u.Host = u.Query().Get("h")
	_, _ = http.DefaultClient.Do(r)
}

// a function that is not read may have written the host
func unreadQ(w http.ResponseWriter, r *http.Request) {
	hook(r)
	_, _ = http.DefaultClient.Do(r)
}

func helperUnreadQ(w http.ResponseWriter, r *http.Request) { helperUnreadQ_send(r) }
func helperUnreadQ_send(q *http.Request) {
	hook(q)
	_, _ = http.DefaultClient.Do(q)
}

// a type of the program's own, with no empty_when_received: handing it on whole reaches the sink

type SearchRequest struct{ Query string }

type repo struct{}

func (repo) Search(q *SearchRequest) {}

func searchQ(req *SearchRequest) { repo{}.Search(req) }

// a field that the row does not name is the client's to choose
func byHost(q *http.Request) {}

func otherFieldQ(w http.ResponseWriter, r *http.Request) { byHost(r) }

func main() {
	for _, h := range []http.HandlerFunc{relay, helper, helper_again, deeper, same, tripper, transport, header, path, copied, rewriteQ, callerWritesQ,
		helperWritesQ, parsedQ, wholeURLQ, pointerQ, bodyQ, forwardQ, dialQ, clonedQ, unreadQ, helperUnreadQ,
		builtQ, withContext, clone, authed, cloner, valued, otherValueQ, clonedWriteQ, contextWriteQ, clonedUnreadQ, contextUnreadQ, stored, captured, urlFieldQ, errorTextQ, anyQ, sscanQ, sscanHelperQ, sscanSendQ, varHostQ, varQ, varTypedQ, sliceQ, structQ, mapQ, closureQ, builtSliceQ, helperVarQ, partQ, bothQ, bothScanQ, litQ, twoQ,
		otherFieldQ} {
		http.Handle("/", h)
	}
	searchQ(nil)
}

// a function that is not read had the request through variadic arguments, a slice, a map, a struct or a closure

var (
	hookVar    func(...any)
	hookVarR   func(...*http.Request)
	hookSlice  func([]*http.Request)
	hookStruct func(box)
	hookMap    func(map[string]any)
	hookAny    func(any)
	hookFunc   func(func())
)

type box struct{ r *http.Request }

func anyQ(w http.ResponseWriter, r *http.Request) {
	hookAny(&r.URL.Host)
	_, _ = http.DefaultClient.Do(r)
}

func sscanQ(w http.ResponseWriter, r *http.Request) {
	_, _ = fmt.Sscan(r.FormValue("b"), &r.URL.Host)
	_, _ = http.DefaultClient.Do(r)
}

func sscanHelperQ(w http.ResponseWriter, r *http.Request) {
	sscanHelperQ_scan(r)
	_, _ = http.DefaultClient.Do(r)
}
func sscanHelperQ_scan(q *http.Request) { _, _ = fmt.Sscan(q.FormValue("b"), &q.URL.Host) }

func sscanSendQ(w http.ResponseWriter, r *http.Request) {
	_, _ = fmt.Sscan(r.FormValue("b"), &r.URL.Host)
	sscanSendQ_send(r)
}
func sscanSendQ_send(q *http.Request) { _, _ = http.DefaultClient.Do(q) }

func varHostQ(w http.ResponseWriter, r *http.Request) {
	hookVar(&r.URL.Host)
	_, _ = http.DefaultClient.Do(r)
}

func varQ(w http.ResponseWriter, r *http.Request) {
	hookVar(r)
	_, _ = http.DefaultClient.Do(r)
}

func varTypedQ(w http.ResponseWriter, r *http.Request) {
	hookVarR(r)
	_, _ = http.DefaultClient.Do(r)
}

func sliceQ(w http.ResponseWriter, r *http.Request) {
	hookSlice([]*http.Request{r})
	_, _ = http.DefaultClient.Do(r)
}

func structQ(w http.ResponseWriter, r *http.Request) {
	hookStruct(box{r})
	_, _ = http.DefaultClient.Do(r)
}

func mapQ(w http.ResponseWriter, r *http.Request) {
	hookMap(map[string]any{"r": r})
	_, _ = http.DefaultClient.Do(r)
}

func closureQ(w http.ResponseWriter, r *http.Request) {
	hookFunc(func() { r.Host = "" })
	_, _ = http.DefaultClient.Do(r)
}

func builtSliceQ(w http.ResponseWriter, r *http.Request) {
	b := makeBox(r)
	hookStruct(b)
	_, _ = http.DefaultClient.Do(r)
}
func makeBox(q *http.Request) box { return box{q} }

func helperVarQ(w http.ResponseWriter, r *http.Request) {
	helperVarQ_hook(r)
	_, _ = http.DefaultClient.Do(r)
}
func helperVarQ_hook(q *http.Request) { hookVar(q) }

// it is asked by whose data the function had: one that was given only a part of the request counts too, one more than
// there is
func partQ(w http.ResponseWriter, r *http.Request) {
	hookAny(r.Header)
	_, _ = http.DefaultClient.Do(r)
}

// the call that is not read and the sink are both in a callee (which takes it as any, so that the value is the caller's
// source and no other)
func bothQ(w http.ResponseWriter, r *http.Request) { bothQ_send(r) }
func bothQ_send(v any) {
	q := v.(*http.Request)
	hookAny(q)
	_, _ = http.DefaultClient.Do(q)
}

func bothScanQ(w http.ResponseWriter, r *http.Request) { bothScanQ_send(r) }
func bothScanQ_send(v any) {
	q := v.(*http.Request)
	_, _ = fmt.Sscan("h", &q.URL.Host)
	_, _ = http.DefaultClient.Do(q)
}

// the same in a function literal that captured the request, and two calls down
func litQ(w http.ResponseWriter, r *http.Request) {
	func() {
		hookAny(r)
		_, _ = http.DefaultClient.Do(r)
	}()
}

func twoQ(w http.ResponseWriter, r *http.Request) { twoQ_one(r) }
func twoQ_one(v any)                              { twoQ_two(v) }
func twoQ_two(v any) {
	q := v.(*http.Request)
	hookVar(q)
	_, _ = http.DefaultClient.Do(q)
}
