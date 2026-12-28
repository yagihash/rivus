// Package newrequest: http.NewRequest and NewRequestWithContext put each argument in the fields it makes: the URL in URL
// and Host, the method in Method, the body in Body, the context in what Context gives. A read of another field has no flow,
// a read of the whole request has all of them.
package newrequest

import (
	"context"
	"io"
	"net/http"
	"net/http/httputil"
	"strings"

	"example.com/cases/lib"
)

type key struct{}

func bodyURL() {
	v := lib.Source() // @source(bodyURL)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	lib.Sink(q.URL.Path) // @sink(none)
}

func urlMethod() {
	v := lib.Source() // @source(urlMethod)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.Method) // @sink(none)
}

func urlURL() {
	v := lib.Source() // @source(urlURL)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.URL.Path) // @sink(urlURL)
}

func bodyBody() {
	v := lib.Source() // @source(bodyBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	b, _ := io.ReadAll(q.Body)
	lib.SinkBytes(b) // @sink(bodyBody)
}

func methodMethod() {
	v := lib.Source() // @source(methodMethod)
	q, _ := http.NewRequest(v, "http://x/", nil)
	lib.Sink(q.Method)   // @sink(methodMethod)
	lib.Sink(q.URL.Path) // @sink(none)
}

func urlHost() {
	v := lib.Source()                                // @source(urlHost)
	q, _ := http.NewRequest("GET", "http://"+v, nil) // @sink(urlHost)
	lib.Sink(q.Host)                                 // @sink(urlHost)
}

func urlProto() {
	v := lib.Source() // @source(urlProto)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.Proto) // @sink(none)
}

func urlRequestURI() {
	v := lib.Source() // @source(urlRequestURI)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.RequestURI) // @sink(none)
}

func urlHeader() {
	v := lib.Source() // @source(urlHeader)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.Header.Get("X")) // @sink(none)
}

func urlRemoteAddr() {
	v := lib.Source() // @source(urlRemoteAddr)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.RemoteAddr) // @sink(none)
}

func urlPattern() {
	v := lib.Source() // @source(urlPattern)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.Pattern) // @sink(none)
}

func queryForm() {
	v := lib.Source() // @source(queryForm)
	q, _ := http.NewRequest("GET", "http://x/?a="+v, nil)
	_ = q.FormValue("a")
	lib.Sink(q.Form.Get("a")) // @sink(queryForm)
}

func bodyForm() {
	v := lib.Source() // @source(bodyForm)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	lib.Sink(q.PostForm.Get("a")) // @sink(bodyForm)
}

func setHeader() {
	v := lib.Source() // @source(setHeader)
	q, _ := http.NewRequest("GET", "http://x/", nil)
	q.Header.Set("X", v)
	lib.Sink(q.Header.Get("X")) // @sink(setHeader)
}

func doURL() {
	v := lib.Source() // @source(doURL)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	http.DefaultClient.Do(q) // @sink(doURL)
}

func doBody() {
	v := lib.Source() // @source(doBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	http.DefaultClient.Do(q) // @sink(doBody)
}

func dumpURL() {
	v := lib.Source() // @source(dumpURL)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	d, _ := httputil.DumpRequestOut(q, true)
	lib.SinkBytes(d) // @sink(dumpURL)
}

func dumpBody() {
	v := lib.Source() // @source(dumpBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	d, _ := httputil.DumpRequestOut(q, true)
	lib.SinkBytes(d) // @sink(dumpBody)
}

func passURL() {
	v := lib.Source() // @source(passURL)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	readURL(q)
}

func passBody() {
	v := lib.Source() // @source(passBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	readBody(q)
}

func withContextURL() {
	v := lib.Source() // @source(withContextURL)
	// the rows of WithContext and Clone give the whole request to the whole result, so Method holds the URL after them
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.WithContext(context.Background()).URL.Path) // @sink(withContextURL)
	lib.Sink(q.WithContext(context.Background()).Method)   // @sink(withContextURL)
}

func withContextBody() {
	v := lib.Source() // @source(withContextBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	b, _ := io.ReadAll(q.WithContext(context.Background()).Body)
	lib.SinkBytes(b) // @sink(withContextBody)
}

func cloneURL() {
	v := lib.Source() // @source(cloneURL)
	// the rows of WithContext and Clone give the whole request to the whole result, so Method holds the URL after them
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	lib.Sink(q.Clone(context.Background()).URL.Path) // @sink(cloneURL)
	lib.Sink(q.Clone(context.Background()).Method)   // @sink(cloneURL)
}

func cloneBody() {
	v := lib.Source() // @source(cloneBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	b, _ := io.ReadAll(q.Clone(context.Background()).Body)
	lib.SinkBytes(b) // @sink(cloneBody)
}

func ctxValue() {
	v := lib.Source() // @source(ctxValue)
	q, _ := http.NewRequestWithContext(context.WithValue(context.Background(), key{}, v), "GET", "http://x/", nil)
	lib.Sink(q.Context().Value(key{}).(string)) // @sink(ctxValue)
	lib.Sink(q.URL.Path)                        // @sink(none)
}

func ctxClone() {
	v := lib.Source() // @source(ctxClone)
	q, _ := http.NewRequestWithContext(context.WithValue(context.Background(), key{}, v), "GET", "http://x/", nil)
	lib.Sink(q.Clone(q.Context()).Context().Value(key{}).(string)) // @sink(ctxClone)
}

func bodyGetBody() {
	v := lib.Source() // @source(bodyGetBody)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	lib.SinkAny(q.GetBody) // @sink(bodyGetBody)
}

func bodyContentLength() {
	v := lib.Source() // @source(bodyContentLength)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	lib.SinkAny(q.ContentLength) // @sink(none)
}

func bodyMultipart() {
	v := lib.Source() // @source(bodyMultipart)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	lib.SinkAny(q.MultipartForm) // @sink(bodyMultipart)
}

// readURL and readBody take any: a parameter of type *http.Request is a source of its own.
func readURL(x any) {
	q := x.(*http.Request)
	lib.Sink(q.URL.Path) // @sink(passURL)
}

func readBody(x any) {
	q := x.(*http.Request)
	b, _ := io.ReadAll(q.Body)
	lib.SinkBytes(b) // @sink(passBody)
}
