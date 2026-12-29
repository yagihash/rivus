// Package main holds the shapes of a context given to a copy of a request (WithContext, Clone): the context goes to
// the context of the copy and to no other part of it.
package main

import (
	"context"
	"net/http"
	"os/exec"
	"time"
)

// The URL of each of these requests is constant: nothing of the received request chooses where it is sent.

func withContext(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequest("GET", "http://b.invalid/x", nil)
	http.DefaultClient.Do(req.WithContext(r.Context()))
}

func newWithContext(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequestWithContext(r.Context(), "GET", "http://b.invalid/x", nil)
	http.DefaultClient.Do(req)
}

func withTimeout(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://b.invalid/x", nil)
	http.DefaultClient.Do(req)
}

func cloneContext(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequest("GET", "http://b.invalid/x", nil)
	http.DefaultClient.Do(req.Clone(r.Context()))
}

func contextArgument(w http.ResponseWriter, r *http.Request) {
	fetch(r.Context(), "http://b.invalid/x")
}

func fetch(ctx context.Context, u string) {
	req, _ := http.NewRequest("GET", u, nil)
	req = req.WithContext(ctx)
	http.DefaultClient.Do(req)
}

func headerAndBody(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequestWithContext(r.Context(), "POST", "http://b.invalid/x", r.Body)
	req.Header.Set("X-Id", r.Header.Get("X-Id"))
	req.URL.RawQuery = r.URL.RawQuery
	http.DefaultClient.Do(req)
}

// What was written to the URL of a request is in the URL of its copy.

func hostWithContext(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequest("GET", "http://b.invalid/x", nil)
	req.URL.Host = r.FormValue("h")
	http.DefaultClient.Do(req.WithContext(r.Context()))
}

func hostClone(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequest("GET", "http://b.invalid/x", nil)
	req.URL.Host = r.FormValue("h")
	http.DefaultClient.Do(req.Clone(r.Context()))
}

// A value put into the context is read from the context of the copy.

type key struct{}

func direct(w http.ResponseWriter, r *http.Request) {
	r2 := r.WithContext(context.WithValue(r.Context(), key{}, r.FormValue("v")))
	exec.Command("sh", "-c", r2.Context().Value(key{}).(string)).Run()
}

func cloned(w http.ResponseWriter, r *http.Request) {
	r2 := r.Clone(context.WithValue(r.Context(), key{}, r.FormValue("v")))
	exec.Command("sh", "-c", r2.Context().Value(key{}).(string)).Run()
}

func fresh(w http.ResponseWriter, r *http.Request) {
	n, _ := http.NewRequest("GET", "http://b.invalid", nil)
	n = n.WithContext(context.WithValue(context.Background(), key{}, r.FormValue("v")))
	exec.Command("sh", "-c", n.Context().Value(key{}).(string)).Run()
}

func use(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", r.Context().Value(key{}).(string)).Run()
}

func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := http.NewRequest("GET", "http://b.invalid", nil)
		next.ServeHTTP(w, n.WithContext(context.WithValue(r.Context(), key{}, r.FormValue("v"))))
	})
}

func user(r *http.Request) string { return r.Context().Value(key{}).(string) }

func helper(w http.ResponseWriter, r *http.Request) {
	n, _ := http.NewRequest("GET", "http://b.invalid", nil)
	n = n.WithContext(context.WithValue(context.Background(), key{}, r.FormValue("v")))
	exec.Command("sh", "-c", user(n)).Run()
}

func main() {
	for p, h := range map[string]http.HandlerFunc{
		"/1": withContext, "/2": newWithContext, "/3": withTimeout, "/4": cloneContext, "/5": contextArgument,
		"/6": headerAndBody, "/7": hostWithContext, "/8": hostClone, "/9": direct, "/10": cloned, "/11": fresh,
		"/12": helper,
	} {
		http.HandleFunc(p, h)
	}
	http.Handle("/13", middleware(http.HandlerFunc(use)))
	http.ListenAndServe(":1", nil)
}
