package main

import (
	"strings"
	"testing"
)

// writeOtelContribProject is a program that vendors stubs of the integration modules of OpenTelemetry, of versions that
// still have what later ones removed, and of gin. The bodies of the stubs drop what they are given, so a finding comes
// from the rows.
func writeOtelContribProject(t *testing.T, main string) string {
	t.Helper()
	const (
		otel     = "go.opentelemetry.io/otel"
		otelhttp = "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
		otelgrpc = "go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
		otelgin  = "go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
		gin      = "github.com/gin-gonic/gin"
		grpc     = "google.golang.org/grpc"
	)
	modules := []struct {
		path, version string
		packages      []string
	}{
		{otel + "/trace", "v1.48.0", []string{otel + "/trace"}},
		{otelhttp, "v0.61.0", []string{otelhttp}},
		{otelgrpc, "v0.60.0", []string{otelgrpc, otelgrpc + "/filters/interceptor"}},
		{otelgin, "v0.73.0", []string{otelgin}},
		{gin, "v1.12.0", []string{gin}},
		{grpc, "v1.85.0", []string{grpc + "/metadata"}},
	}
	var require, vendored strings.Builder
	for _, m := range modules {
		require.WriteString("\t" + m.path + " " + m.version + "\n")
		vendored.WriteString("# " + m.path + " " + m.version + "\n## explicit; go 1.21\n" + strings.Join(m.packages, "\n") + "\n")
	}
	root := t.TempDir()
	v := "vendor/"
	writeTree(t, root, map[string]string{
		"go.mod":             "module example.com/app\n\ngo 1.21\n\nrequire (\n" + require.String() + ")\n",
		"vendor/modules.txt": vendored.String(),
		v + otel + "/trace/trace.go": `package trace

type TraceState struct{ v string }

func (s TraceState) String() string { return s.v }

type SpanContext struct{ s TraceState }

func (c SpanContext) TraceState() TraceState { return c.s }
`,
		v + otelhttp + "/otelhttp.go": `package otelhttp

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

func Get(ctx context.Context, targetURL string) (*http.Response, error)  { return nil, nil }
func Head(ctx context.Context, targetURL string) (*http.Response, error) { return nil, nil }
func Post(ctx context.Context, targetURL, contentType string, body io.Reader) (*http.Response, error) {
	return nil, nil
}
func PostForm(ctx context.Context, targetURL string, data url.Values) (*http.Response, error) {
	return nil, nil
}

type Transport struct{}

func NewTransport(base http.RoundTripper) *Transport                  { return &Transport{} }
func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) { return nil, nil }

func ContextWithStartTime(parent context.Context, start time.Time) context.Context {
	return context.Background()
}
func StartTimeFromContext(ctx context.Context) time.Time { return time.Time{} }
`,
		v + otelgrpc + "/otelgrpc.go": `package otelgrpc

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/metadata"
)

type InterceptorInfo struct{ Method string }

type InterceptorFilter func(*InterceptorInfo) bool

type Baggage struct{ v string }

func Extract(ctx context.Context, md *metadata.MD) (Baggage, trace.SpanContext) {
	return Baggage{}, trace.SpanContext{}
}
`,
		v + otelgrpc + "/filters/interceptor/interceptor.go": `package interceptor

import "` + otelgrpc + `"

func All(fs ...otelgrpc.InterceptorFilter) otelgrpc.InterceptorFilter { return nil }
func MethodName(n string) otelgrpc.InterceptorFilter                  { return nil }
`,
		v + otelgin + "/gin.go": `package otelgin

import "github.com/gin-gonic/gin"

func HTML(c *gin.Context, code int, name string, obj any) {}
`,
		v + gin + "/gin.go": `package gin

import "strings"

type errorMsgs []string

func (e errorMsgs) String() string { return strings.Join(e, "") }

type Context struct{ Errors errorMsgs }
`,
		v + grpc + "/metadata/metadata.go": `package metadata

type MD map[string][]string

func Pairs(kv ...string) MD { return MD{kv[0]: {kv[1]}} }
`,
		"main.go": main,
	})
	return root
}

// What the rows of go-otel-contrib-replace.yaml carry through the integration modules, and what they end.
func TestOtelContribRows(t *testing.T) {
	t.Parallel()
	const (
		otelhttp = `"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"`
		otelgrpc = `"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"`
		filters  = `"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc/filters/interceptor"`
		otelgin  = `"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"github.com/gin-gonic/gin"`
	)
	cases := []struct {
		name, imports, body string
		flags               []string
		want                bool
	}{
		{name: "a start time keeps its zone", imports: otelhttp + "\n\t\"fmt\"\n\t\"time\"",
			body: `		at := time.Now().In(time.FixedZone(q, 0))
		ctx := otelhttp.ContextWithStartTime(context.Background(), at)
		exec.Command(fmt.Sprint(otelhttp.StartTimeFromContext(ctx))).Run()`,
			want: true},
		{name: "the start time of a request's context", imports: otelhttp + "\n\t\"fmt\"",
			body: `		_ = q
		exec.Command(fmt.Sprint(otelhttp.StartTimeFromContext(r.Context()))).Run()`,
			want: true},
		{name: "the start time of an empty context", imports: otelhttp + "\n\t\"fmt\"",
			body: `		_ = q
		exec.Command(fmt.Sprint(otelhttp.StartTimeFromContext(context.Background()))).Run()`},
		{name: "the error of Get names the URL", imports: otelhttp,
			body: `		_, err := otelhttp.Get(context.Background(), q)
		exec.Command(err.Error()).Run()`,
			want: true},
		{name: "the error of Head names the URL", imports: otelhttp,
			body: `		_, err := otelhttp.Head(context.Background(), q)
		exec.Command(err.Error()).Run()`,
			want: true},
		{name: "the error of Post names the URL", imports: otelhttp,
			body: `		_, err := otelhttp.Post(context.Background(), q, "text/plain", nil)
		exec.Command(err.Error()).Run()`,
			want: true},
		{name: "the error of PostForm names the URL", imports: otelhttp,
			body: `		_, err := otelhttp.PostForm(context.Background(), q, nil)
		exec.Command(err.Error()).Run()`,
			want: true},
		{name: "the error of Get does not name the context", imports: otelhttp,
			body: `		_, err := otelhttp.Get(context.WithValue(context.Background(), 1, q), "https://example.com")
		exec.Command(err.Error()).Run()`},
		{name: "the error of a transport names the request", imports: otelhttp,
			body: `		req, _ := http.NewRequest("GET", q, nil)
		_, err := otelhttp.NewTransport(nil).RoundTrip(req)
		exec.Command(err.Error()).Run()`,
			want: true},
		{name: "the extracted span context has the trace state", imports: otelgrpc + "\n\t\"google.golang.org/grpc/metadata\"",
			body: `		md := metadata.Pairs("tracestate", q)
		_, sc := otelgrpc.Extract(context.Background(), &md)
		exec.Command(sc.TraceState().String()).Run()`,
			want: true},
		{name: "a page keeps the name of its template in the errors", imports: otelgin,
			body: `		c := new(gin.Context)
		otelgin.HTML(c, 200, q, nil)
		exec.Command(c.Errors.String()).Run()`,
			want: true},
		{name: "a page keeps its data in the errors", imports: otelgin,
			body: `		c := new(gin.Context)
		otelgin.HTML(c, 200, "page", q)
		exec.Command(c.Errors.String()).Run()`,
			want: true},
		{name: "a page keeps a number of its data in the errors", imports: otelgin + "\n\t\"strconv\"",
			body: `		n, _ := strconv.Atoi(q)
		c := new(gin.Context)
		otelgin.HTML(c, 200, "page", n)
		exec.Command(c.Errors.String()).Run()`,
			flags: []string{"-numeric-taint"}, want: true},
		{name: "a page of constants", imports: otelgin,
			body: `		_ = q
		c := new(gin.Context)
		otelgin.HTML(c, 200, "page", nil)
		exec.Command(c.Errors.String()).Run()`},
		{name: "a filter holds nothing to read", imports: filters + "\n\t\"fmt\"",
			body: `		exec.Command(fmt.Sprint(interceptor.MethodName(q))).Run()`},
		{name: "the same value beside the filter", imports: filters + "\n\t\"fmt\"",
			body: `		_ = interceptor.MethodName("m")
		exec.Command(fmt.Sprint(q)).Run()`,
			want: true},
		{name: "a filter of the program still sees what it captures", imports: otelgrpc + "\n\t" + filters,
			body: `		_ = interceptor.All(func(i *otelgrpc.InterceptorInfo) bool { return exec.Command(q).Run() == nil })`,
			want: true},
	}
	var programs []packCase
	for _, c := range cases {
		// context is used by some cases only
		programs = append(programs, packCase{name: c.name, imports: "\t\"context\"\n\t" + c.imports,
			body: "		_ = context.Background\n" + c.body, flags: c.flags})
	}
	results := analyzeCasesByFlags(t, writeOtelContribProject, programs)
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := results[i]
			// a stub or a case that does not build would find nothing whatever the rows say
			for _, u := range got.rep.Uncertainties {
				if u.Kind == "missing_source" {
					t.Fatalf("not all of the program was read: %+v", u)
				}
			}
			for _, u := range got.uncertainties {
				// a function with no row is guessed, which gives some of the findings too: the note tells the two apart
				// (a function given to a library has a note of its own, with or without a row)
				if u.Kind != "func_value_into_dependency" && strings.Contains(u.Symbol, "go.opentelemetry.io/contrib/") {
					t.Errorf("no row for %s: %s", u.Symbol, u.Kind)
				}
			}
			// the URL of a request is a sink of its own: only what reaches the command counts
			found := false
			for _, f := range got.findings {
				found = found || f.Category == "command_injection"
			}
			if found != c.want {
				t.Errorf("finding = %v, want %v", found, c.want)
			}
			if l, not := packOf(got.rep, "go/otel-contrib-replace"); l == nil || l.BodiesReplaced == 0 {
				t.Errorf("go/otel-contrib-replace: loaded = %+v, not loaded = %+v", l, not)
			}
		})
	}
}
