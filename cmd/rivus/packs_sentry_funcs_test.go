package main

import (
	"strings"
	"testing"
)

// writeSentryFuncsProject is writeSentryMethodsProject with the package functions that make values. As there, the bodies
// drop what the rows carry, and the two that take nothing keep what CaptureMessage was given, which the rows send away.
func writeSentryFuncsProject(t *testing.T, main string) string {
	t.Helper()
	root := writeSentryMethodsProject(t, main)
	writeTree(t, root, map[string]string{
		"vendor/github.com/getsentry/sentry-go/functions.go": `package sentry

import (
	"errors"
	"runtime"
)

func DynamicSamplingContextFromHeader(h []byte) (DynamicSamplingContext, error) {
	return DynamicSamplingContext{}, errors.New("")
}
func DynamicSamplingContextFromScope(s *Scope, c *Client) DynamicSamplingContext {
	return DynamicSamplingContext{}
}
func DynamicSamplingContextFromTransaction(s *Span) DynamicSamplingContext {
	return DynamicSamplingContext{}
}

type TraceParentContext struct{ Name string }

func ParseTraceParentContext(h []byte) (TraceParentContext, bool) { return TraceParentContext{}, false }
func PropagationContextFromHeaders(trace, baggage string) (PropagationContext, error) {
	return PropagationContext{}, errors.New("")
}
func NewDsn(u string) (*Dsn, error) { return &Dsn{}, errors.New("") }

type Frame struct{ Filename string }

func NewFrame(f runtime.Frame) Frame           { return Frame{} }
func Float64MetricValue(v float64) MetricValue { return MetricValue{} }
func Int64MetricValue(v int64) MetricValue     { return MetricValue{} }
func NewMockLogEntry() *MockLogEntry           { return &MockLogEntry{Attributes: map[string]any{"k": last}} }
`,
	})
	return root
}

// The package functions of sentry-go that make a value carry what they are given, and leave no note of a call with no row.
func TestSentryReplacementPackFunctions(t *testing.T) {
	t.Parallel()
	const sentry = `"github.com/getsentry/sentry-go"`
	ones := []struct{ name, imports, body string }{
		{"the sampling context of a baggage header", sentry, `		d, _ := sentry.DynamicSamplingContextFromHeader([]byte(q))
		exec.Command(d.Entries).Run()`},
		{"the error of a baggage header", sentry, `		_, err := sentry.DynamicSamplingContextFromHeader([]byte(q))
		exec.Command(err.Error()).Run()`},
		{"the sampling context of a scope", sentry, `		sc := sentry.NewScope()
		sc.SetPropagationContext(sentry.PropagationContext{DSC: q})
		exec.Command(sentry.DynamicSamplingContextFromScope(sc, nil).Entries).Run()`},
		{"the sampling context of a client", sentry, `		c, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		exec.Command(sentry.DynamicSamplingContextFromScope(sentry.NewScope(), c).Entries).Run()`},
		{"the sampling context of a transaction", sentry, `		d := sentry.DynamicSamplingContextFromTransaction(&sentry.Span{Description: q})
		exec.Command(d.Entries).Run()`},
		{"the ids of a trace header", sentry, `		p, _ := sentry.ParseTraceParentContext([]byte(q))
		exec.Command(p.Name).Run()`},
		{"the trace header of the headers", sentry, `		p, _ := sentry.PropagationContextFromHeaders(q, "")
		exec.Command(p.DSC).Run()`},
		{"the baggage header of the headers", sentry, `		p, _ := sentry.PropagationContextFromHeaders("", q)
		exec.Command(p.DSC).Run()`},
		{"the error of the baggage header of the headers", sentry, `		_, err := sentry.PropagationContextFromHeaders("", q)
		exec.Command(err.Error()).Run()`},
		{"the error of the headers keeps the trace header it had with no row", sentry, `		_, err := sentry.PropagationContextFromHeaders(q, "")
		exec.Command(err.Error()).Run()`},
		{"the parts of a DSN", sentry, `		d, _ := sentry.NewDsn(q)
		exec.Command(d.Key).Run()`},
		{"the error of a DSN", sentry, `		_, err := sentry.NewDsn(q)
		exec.Command(err.Error()).Run()`},
		{"the file of a runtime frame", `"runtime"
	` + sentry, `		exec.Command(sentry.NewFrame(runtime.Frame{File: q}).Filename).Run()`},
	}
	kept := []struct {
		name, imports, body string
		numeric             bool
	}{
		{name: "a new mock entry holds nothing of the program", imports: sentry, body: `		sentry.CaptureMessage(q)
		exec.Command(sentry.NewMockLogEntry().Attributes["k"].(string)).Run()
		m := sentry.NewMockLogEntry()
		m.String("k", q)
		exec.Command("kept", m.Attributes["k"].(string)).Run()`},
		{name: "whether a trace header parses takes nothing of it", imports: `"strconv"
	` + sentry, body: `		p, ok := sentry.ParseTraceParentContext([]byte(q))
		exec.Command(strconv.FormatBool(ok)).Run()
		exec.Command("kept", p.Name).Run()`, numeric: true},
	}
	metrics := []struct{ name, call string }{
		{"a metric value of a float holds it", `sentry.Float64MetricValue(float64(n)).F`},
		{"a metric value of an int holds it", `sentry.Int64MetricValue(int64(n)).N`},
	}

	// one program for all of them, in the order ones, kept, metrics
	var programs []packCase
	for _, c := range ones {
		programs = append(programs, packCase{name: c.name, imports: c.imports, body: c.body})
	}
	for _, c := range kept {
		programs = append(programs, packCase{name: c.name, imports: c.imports, body: c.body})
	}
	for _, c := range metrics {
		programs = append(programs, packCase{name: c.name, imports: `"strconv"
	` + sentry, body: `		n, _ := strconv.Atoi(q)
		exec.Command(strconv.Itoa(int(` + c.call + `))).Run()`})
	}
	results := analyzeCases(t, writeSentryFuncsProject, programs, nil, []string{"-numeric-taint"})
	const plain, numeric = 0, 1
	// sinks checks that no call into sentry-go is left uncertain and gives the sinks of the findings of a case.
	sinks := func(t *testing.T, run, i int) []string {
		t.Helper()
		got := results[run][i]
		for _, u := range got.rep.Uncertainties {
			if strings.Contains(u.Detail, "getsentry/sentry-go.") {
				t.Errorf("uncertainty of a call into sentry-go: %s: %s", u.Kind, u.Detail)
			}
		}
		var sinks []string
		for _, f := range got.findings {
			sinks = append(sinks, f.Sink.Snippet)
		}
		return sinks
	}
	for i, c := range ones {
		t.Run(c.name, func(t *testing.T) {
			if got := sinks(t, plain, i); len(got) != 1 {
				t.Errorf("findings = %q, want one", got)
			}
		})
	}
	// A row that says nothing comes back, beside a flow of the same program that does.
	for i, c := range kept {
		t.Run(c.name, func(t *testing.T) {
			run := plain
			if c.numeric {
				run = numeric
			}
			if got := sinks(t, run, len(ones)+i); len(got) != 1 || !strings.Contains(got[0], `"kept"`) {
				t.Errorf("findings = %q, want only the one of \"kept\"", got)
			}
		})
	}
	for i, c := range metrics {
		t.Run(c.name, func(t *testing.T) {
			if got := sinks(t, numeric, len(ones)+len(kept)+i); len(got) != 1 {
				t.Errorf("findings with -numeric-taint = %q, want one", got)
			}
			if got := sinks(t, plain, len(ones)+len(kept)+i); len(got) != 0 {
				t.Errorf("findings without -numeric-taint = %q", got)
			}
		})
	}
}
