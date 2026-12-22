// Package fixedhost holds URLs built from a request value, with and without a constant beginning that fixes the host.
package fixedhost

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// A function whose name ends in Q has an ssrf or open_redirect finding, one that does not has none
// (cmd/rivus/go_fixed_url_host_test.go).

const api = "https://api.example.com"

func q(r *http.Request) string { return r.URL.Query().Get("q") }

// --- the constant beginning names the host: not a sink

func sprintfPath(r *http.Request) {
	u := fmt.Sprintf("https://api.example.com/users/%s/installation", url.PathEscape(q(r)))
	http.NewRequestWithContext(r.Context(), http.MethodGet, u, nil)
}

func concatPath(r *http.Request) {
	http.Get("https://api.example.com/users/" + q(r))
}

func constantsJoined(r *http.Request) {
	http.Get(api + "/users/" + q(r))
}

func slashInASeparatePart(r *http.Request) {
	http.Get(api + "/" + q(r))
}

func queryAfterHost(r *http.Request) {
	http.Get("http://api.example.com?name=" + q(r))
}

func fragmentAfterHost(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "https://app.example.com#"+q(r), http.StatusFound)
}

func portAndUser(r *http.Request) {
	http.Get("https://user@api.example.com:8443/v1/" + q(r))
}

func appended(r *http.Request) {
	u := "https://api.example.com/search?"
	u += "q=" + q(r)
	http.Get(u)
}

func eitherBase(r *http.Request) {
	u := "https://api.example.com/v1/"
	if r.Method == http.MethodPost {
		u = "https://upload.example.com/v1/"
	}
	http.Get(u + q(r))
}

func inALoop(r *http.Request) {
	u := "https://api.example.com/?"
	for _, v := range r.URL.Query()["v"] {
		u += "&v=" + v
	}
	http.Get(u)
}

func sprintfPercent(r *http.Request) {
	http.Get(fmt.Sprintf("https://api.example.com/a%%20b/%s", q(r)))
}

// --- the host can still be changed by the value: a sink, as before

func noSeparatorQ(r *http.Request) {
	http.Get("https://api.example.com" + q(r))
}

func noSeparatorSprintfQ(r *http.Request) {
	http.Get(fmt.Sprintf("https://api.example.com%s", q(r)))
}

func insideTheHostQ(r *http.Request) {
	http.Get("https://" + q(r) + ".example.com/")
}

func insideTheHostSprintfQ(r *http.Request) {
	http.Get(fmt.Sprintf("https://%s.example.com/", q(r)))
}

func emptyHostQ(r *http.Request) {
	http.Get("https:///" + q(r))
}

func noSchemeQ(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/"+q(r), http.StatusFound)
}

func schemeRelativeQ(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "//example.com/"+q(r), http.StatusFound)
}

func otherSchemeQ(r *http.Request) {
	http.Get("dns://resolver.example.com/" + q(r))
}

func backslashQ(r *http.Request) {
	http.Get("https://api.example.com\\@/" + q(r))
}

func variableBaseQ(r *http.Request) {
	http.Get(os.Getenv("BASE") + "/users/" + q(r))
}

func oneBaseOpenQ(r *http.Request) {
	u := "https://api.example.com/v1/"
	if r.Method == http.MethodPost {
		u = "https://api.example.com"
	}
	http.Get(u + q(r))
}

func wholeValueQ(r *http.Request) {
	u := "https://api.example.com/"
	if r.Method == http.MethodPost {
		u = q(r)
	}
	http.Get(u)
}

func rewrittenQ(r *http.Request) {
	http.Get(strings.TrimPrefix("https://api.example.com/"+q(r), "https://api.example.com/"))
}

func parameterBase(base string, r *http.Request) {
	http.Get(base + "/users/" + q(r))
}

func callerOfParameterBaseQ(r *http.Request) {
	parameterBase("https://api.example.com", r)
}

// --- a function value is called the same way

func valueCall(r *http.Request) {
	get := http.Get
	get("https://api.example.com/" + q(r))
}

// a slice is written in place, so the constant converted to it says nothing about the string read from it

func overwrittenBytesQ(r *http.Request) {
	b := []byte("https://api.example.com/v1/")
	copy(b[8:], r.URL.Query().Get("host"))
	http.Get(string(b) + q(r))
}

func overwrittenRunesQ(r *http.Request) {
	b := []rune("https://api.example.com/v1/")
	copy(b[8:], []rune(q(r)))
	http.Get(string(b))
}

type address string

func namedString(r *http.Request) {
	a := address("https://api.example.com/")
	http.Get(string(a) + q(r))
}

func valueCallOpenQ(r *http.Request) {
	get := http.Get
	get("https://api.example.com" + q(r))
}
