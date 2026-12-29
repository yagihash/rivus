package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// writeSentryMethodsProject is writeSentryProject with the types whose methods have rows of their own. As there, the bodies
// drop what the rows carry (the sampler is not even called), so a finding tells that the rows were used.
func writeSentryMethodsProject(t *testing.T, main string) string {
	t.Helper()
	root := writeSentryProject(t, "v0.50.1", main)
	const sentry = "vendor/github.com/getsentry/sentry-go"
	writeTree(t, root, map[string]string{
		sentry + "/internal/protocol/dsn.go": `package protocol

import "net/url"

type Dsn struct {
	Key  string
	Port int
	Org  uint64
}

func (d Dsn) GetScheme() string            { return "" }
func (d Dsn) GetPublicKey() string         { return "" }
func (d Dsn) GetSecretKey() string         { return "" }
func (d Dsn) GetHost() string              { return "" }
func (d Dsn) GetPath() string              { return "" }
func (d Dsn) GetProjectID() string         { return "" }
func (d Dsn) GetPort() int                 { return 0 }
func (d Dsn) GetOrgID() uint64             { return 0 }
func (d Dsn) GetAPIURL() *url.URL          { return &url.URL{} }
func (d Dsn) String() string               { return "" }
func (d Dsn) MarshalJSON() ([]byte, error) { return nil, nil }
`,
		sentry + "/methods.go": `package sentry

import (
	"net/url"

	"github.com/getsentry/sentry-go/internal/protocol"
)

type Dsn struct{ protocol.Dsn }

func (d Dsn) RequestHeaders() map[string]string { return map[string]string{} }

type DataCollection struct{ Terms string }

func (d DataCollection) FilterRequestHeaders(h map[string]string) map[string]string  { return map[string]string{} }
func (d DataCollection) FilterResponseHeaders(h map[string]string) map[string]string { return map[string]string{} }
func (d DataCollection) FilterQueryString(q string) string                           { return "" }
func (d DataCollection) FilterURL(u *url.URL) string                                 { return "" }
func (d DataCollection) FilterCookies(v []string) string                             { return "" }
func (d DataCollection) FilterSetCookies(v []string) string                          { return "" }
func (d DataCollection) FilterHTTPBody(b []byte, contentType string) string          { return "" }
func (d DataCollection) CollectQueryParams() bool                                    { return false }

type DynamicSamplingContext struct {
	Entries string
	Frozen  bool
}

func (d DynamicSamplingContext) String() string   { return "" }
func (d DynamicSamplingContext) HasEntries() bool { return false }
func (d DynamicSamplingContext) IsFrozen() bool   { return false }

type MetricValue struct {
	Kind int
	N    int64
	F    float64
}

func (v MetricValue) Type() int                    { return 0 }
func (v MetricValue) Int64() (int64, bool)         { return 0, false }
func (v MetricValue) Float64() (float64, bool)     { return 0, false }
func (v MetricValue) AsInterface() any             { return nil }
func (v MetricValue) MarshalJSON() ([]byte, error) { return nil, nil }

type Option[T any] struct {
	Value T
	IsSet bool
}

func (o Option[T]) Or(d T) T { var z T; return z }

func (p PropagationContext) Map() map[string]any { return map[string]any{} }

type TraceContext struct{ Op string }

func (c TraceContext) Map() map[string]any { return map[string]any{} }

type SpanStatus int

func (s SpanStatus) MarshalJSON() ([]byte, error) { return nil, nil }

type SamplingContext struct{ Name string }

type TracesSampler func(c SamplingContext) float64

func (f TracesSampler) Sample(c SamplingContext) float64 { return 0 }

func (u User) IsEmpty() bool { return false }
`,
	})
	modules := filepath.Join(root, "vendor", "modules.txt")
	data, err := os.ReadFile(modules)
	if err != nil {
		t.Fatal(err)
	}
	const attribute = "github.com/getsentry/sentry-go/attribute\n"
	if !strings.Contains(string(data), attribute) {
		t.Fatalf("no %q in vendor/modules.txt", attribute)
	}
	writeTree(t, root, map[string]string{
		"vendor/modules.txt": strings.Replace(string(data), attribute, attribute+"github.com/getsentry/sentry-go/internal/protocol\n", 1),
	})
	return root
}

// The methods of the library that have a row carry what their bodies give back, and keep what a call with no row carried.
func TestSentryReplacementPackMethods(t *testing.T) {
	t.Parallel()
	const imports = `"net/url"
	"strconv"
	"github.com/getsentry/sentry-go"`
	const uses = `		var _ = url.Parse
		var _ = strconv.Itoa
		n, _ := strconv.Atoi(q)
		_ = n
`
	cases := []struct {
		name, body string
		// whether there is a finding by default, and with -numeric-taint
		plain, numeric bool
	}{
		{"FilterRequestHeaders", `exec.Command(sentry.DataCollection{}.FilterRequestHeaders(map[string]string{"a": q})["a"]).Run()`, true, true},
		{"FilterResponseHeaders", `exec.Command(sentry.DataCollection{}.FilterResponseHeaders(map[string]string{"a": q})["a"]).Run()`, true, true},
		{"FilterQueryString", `exec.Command(sentry.DataCollection{}.FilterQueryString(q)).Run()`, true, true},
		{"FilterURL", `u, _ := url.Parse(q)
		exec.Command(sentry.DataCollection{}.FilterURL(u)).Run()`, true, true},
		{"FilterCookies", `exec.Command(sentry.DataCollection{}.FilterCookies([]string{q})).Run()`, true, true},
		{"FilterSetCookies", `exec.Command(sentry.DataCollection{}.FilterSetCookies([]string{q})).Run()`, true, true},
		{"FilterHTTPBody, the body", `exec.Command(sentry.DataCollection{}.FilterHTTPBody([]byte(q), "x")).Run()`, true, true},
		{"FilterHTTPBody, the content type", `exec.Command(sentry.DataCollection{}.FilterHTTPBody(nil, q)).Run()`, true, true},
		{"FilterQueryString, the configuration", `exec.Command(sentry.DataCollection{Terms: q}.FilterQueryString("a")).Run()`, true, true},
		{"CollectQueryParams", `exec.Command(strconv.FormatBool(sentry.DataCollection{Terms: q}.CollectQueryParams())).Run()`, false, true},
		{"Dsn.RequestHeaders", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.RequestHeaders()["a"]).Run()`, true, true},
		{"Dsn.GetScheme", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.GetScheme()).Run()`, true, true},
		{"Dsn.GetPublicKey", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.GetPublicKey()).Run()`, true, true},
		{"Dsn.GetSecretKey", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.GetSecretKey()).Run()`, true, true},
		{"Dsn.GetHost", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.GetHost()).Run()`, true, true},
		{"Dsn.GetPath", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.GetPath()).Run()`, true, true},
		{"Dsn.GetProjectID", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.GetProjectID()).Run()`, true, true},
		{"Dsn.GetPort", `var d sentry.Dsn
		d.Port = n
		exec.Command(strconv.Itoa(d.GetPort())).Run()`, false, true},
		{"Dsn.GetOrgID", `var d sentry.Dsn
		d.Org = uint64(n)
		exec.Command(strconv.FormatUint(d.GetOrgID(), 10)).Run()`, false, true},
		{"Dsn.GetAPIURL", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.GetAPIURL().Host).Run()`, true, true},
		{"Dsn.String", `var d sentry.Dsn
		d.Key = q
		exec.Command(d.String()).Run()`, true, true},
		{"Dsn.MarshalJSON", `var d sentry.Dsn
		d.Key = q
		b, _ := d.MarshalJSON()
		exec.Command(string(b)).Run()`, true, true},
		{"Dsn.MarshalJSON, the error", `var d sentry.Dsn
		d.Key = q
		_, err := d.MarshalJSON()
		exec.Command(err.Error()).Run()`, true, true},
		{"DynamicSamplingContext.String", `exec.Command(sentry.DynamicSamplingContext{Entries: q}.String()).Run()`, true, true},
		{"DynamicSamplingContext.HasEntries", `exec.Command(strconv.FormatBool(sentry.DynamicSamplingContext{Entries: q}.HasEntries())).Run()`, false, true},
		{"DynamicSamplingContext.IsFrozen", `exec.Command(strconv.FormatBool(sentry.DynamicSamplingContext{Entries: q}.IsFrozen())).Run()`, false, true},
		{"MetricValue.Type", `exec.Command(strconv.Itoa(sentry.MetricValue{Kind: n}.Type())).Run()`, false, true},
		{"MetricValue.Int64", `i, _ := sentry.MetricValue{N: int64(n)}.Int64()
		exec.Command(strconv.FormatInt(i, 10)).Run()`, false, true},
		{"MetricValue.Float64", `f, _ := sentry.MetricValue{F: float64(n)}.Float64()
		exec.Command(strconv.FormatFloat(f, 'f', 1, 64)).Run()`, false, true},
		{"MetricValue.AsInterface", `exec.Command(sentry.MetricValue{Kind: n}.AsInterface().(string)).Run()`, false, true},
		{"MetricValue.MarshalJSON", `b, _ := sentry.MetricValue{Kind: n}.MarshalJSON()
		exec.Command(string(b)).Run()`, false, true},
		{"MetricValue.MarshalJSON, the error", `_, err := sentry.MetricValue{Kind: n}.MarshalJSON()
		exec.Command(err.Error()).Run()`, false, true},
		{"Option.Or, the value", `exec.Command(sentry.Option[string]{Value: q}.Or("d")).Run()`, true, true},
		{"Option.Or, the default", `exec.Command(sentry.Option[string]{}.Or(q)).Run()`, true, true},
		{"PropagationContext.Map", `exec.Command(sentry.PropagationContext{DSC: q}.Map()["a"].(string)).Run()`, true, true},
		{"TraceContext.Map", `exec.Command(sentry.TraceContext{Op: q}.Map()["op"].(string)).Run()`, true, true},
		{"SpanStatus.MarshalJSON", `b, _ := sentry.SpanStatus(n).MarshalJSON()
		exec.Command(string(b)).Run()`, false, true},
		{"SpanStatus.MarshalJSON, the error", `_, err := sentry.SpanStatus(n).MarshalJSON()
		exec.Command(err.Error()).Run()`, false, true},
		{"TracesSampler.Sample calls its receiver with the context", `f := sentry.TracesSampler(func(c sentry.SamplingContext) float64 {
			exec.Command(c.Name).Run()
			return 0
		})
		f.Sample(sentry.SamplingContext{Name: q})`, true, true},
		{"TracesSampler.Sample gives back what its receiver returns", `f := sentry.TracesSampler(func(sentry.SamplingContext) float64 { return float64(n) })
		exec.Command(strconv.FormatFloat(f.Sample(sentry.SamplingContext{}), 'f', 1, 64)).Run()`, false, true},
		{"TracesSampler.Sample, the context", `f := sentry.TracesSampler(func(sentry.SamplingContext) float64 { return 0 })
		exec.Command(strconv.FormatFloat(f.Sample(sentry.SamplingContext{Name: q}), 'f', 1, 64)).Run()`, false, true},
		// the pair of the next: the field that IsEmpty reads does reach the command
		{"a field of a user", `exec.Command(sentry.User{ID: q}.ID).Run()`, true, true},
		{"User.IsEmpty", `exec.Command(strconv.FormatBool(sentry.User{ID: q}.IsEmpty())).Run()`, false, false},
	}
	var programs []packCase
	for _, c := range cases {
		programs = append(programs, packCase{name: c.name, imports: imports, body: uses + "		" + c.body})
	}
	flagSets := [][]string{nil, {"-numeric-taint"}}
	results := analyzeCases(t, writeSentryMethodsProject, programs, flagSets...)
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for n, want := range []bool{c.plain, c.numeric} {
				flags, got := flagSets[n], results[n][i]
				if found := len(got.findings) > 0; found != want {
					t.Errorf("%v: finding = %v, want %v", flags, found, want)
				}
				// a row is used: without one the call is guessed, and said to be. All of the program, since a note
				// of one callee is kept once.
				for _, u := range got.rep.Uncertainties {
					if u.Kind == taint.KindUnmodeledLibraryCall && strings.Contains(u.Symbol, "getsentry") {
						t.Errorf("%v: %s is guessed", flags, u.Symbol)
					}
				}
			}
		})
	}
}
