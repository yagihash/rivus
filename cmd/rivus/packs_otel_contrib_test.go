package main

import (
	"fmt"
	"strings"
	"testing"
)

// writeOtelHTTPProject is a program that vendors a stub of otelhttp whose Get, Head, Post and PostForm are written as the
// ones before v0.65 are: the URL goes to http.NewRequestWithContext.
func writeOtelHTTPProject(t *testing.T, version, main string) string {
	t.Helper()
	const otelhttp = "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"go.mod":             "module example.com/app\n\ngo 1.21\n\nrequire " + otelhttp + " " + version + "\n",
		"vendor/modules.txt": "# " + otelhttp + " " + version + "\n## explicit; go 1.21\n" + otelhttp + "\n",
		"vendor/" + otelhttp + "/client.go": `package otelhttp

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
)

var DefaultClient = &http.Client{}

func Get(ctx context.Context, targetURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, http.NoBody)
	if err != nil {
		return nil, err
	}
	return DefaultClient.Do(req)
}

func Head(ctx context.Context, targetURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, targetURL, http.NoBody)
	if err != nil {
		return nil, err
	}
	return DefaultClient.Do(req)
}

func Post(ctx context.Context, targetURL, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	return DefaultClient.Do(req)
}

func PostForm(ctx context.Context, targetURL string, data url.Values) (*http.Response, error) {
	return Post(ctx, targetURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
}
`,
		"main.go": main,
	})
	return root
}

// The URL of Get, Head, Post and PostForm of otelhttp is an ssrf sink, whether the replacement pack stands for the bodies or
// they are read (a version that it does not check).
func TestOtelHTTPSinks(t *testing.T) {
	t.Parallel()
	calls := []struct{ name, format string }{
		{"Get", "otelhttp.Get(r.Context(), URL)"},
		{"Head", "otelhttp.Head(r.Context(), URL)"},
		{"Post", `otelhttp.Post(r.Context(), URL, "text/plain", strings.NewReader("x"))`},
		{"PostForm", "otelhttp.PostForm(r.Context(), URL, url.Values{})"},
	}
	urls := []struct {
		name, url string
		want      bool
	}{
		{"tainted URL", "q", true},
		{"constant host", `"https://api.example.com/users/" + q`, false},
	}
	const imports = `	"net/url"
	"strings"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"`
	for _, version := range []string{"v0.64.0", "v0.60.0"} {
		var programs []packCase
		var wants []bool
		for _, c := range calls {
			for _, u := range urls {
				// each case uses every import
				body := "\t\t_, _, _ = exec.Command, url.Values{}, strings.NewReader\n\t\t" + strings.Replace(c.format, "URL", u.url, 1)
				programs = append(programs, packCase{name: version + " " + c.name + " " + u.name, imports: imports, body: body})
				wants = append(wants, u.want)
			}
		}
		write := func(t *testing.T, main string) string { return writeOtelHTTPProject(t, version, main) }
		results := analyzeCases(t, write, programs, nil)[0]
		for i, p := range programs {
			t.Run(p.name, func(t *testing.T) {
				var got []string
				for _, f := range results[i].findings {
					got = append(got, fmt.Sprintf("%s %+v", f.Category, f.Sink))
				}
				t.Log(got)
				l, not := packOf(results[i].rep, "go/otel-contrib")
				if l == nil {
					t.Fatalf("go/otel-contrib not loaded: %+v", not)
				}
				if (len(got) > 0) != wants[i] {
					t.Errorf("findings = %q, want any = %v", got, wants[i])
				}
			})
		}
	}
}
