package main

import "testing"

// writeOtelTraceProject is a program that vendors stubs of the trace packages of OpenTelemetry Go. The bodies of the stubs
// drop every value and call no function, so a finding comes from the rows of the pack.
func writeOtelTraceProject(t *testing.T, main string) string {
	t.Helper()
	root := t.TempDir()
	const otel = "go.opentelemetry.io/otel"
	v := "vendor/" + otel + "/trace"
	writeTree(t, root, map[string]string{
		"go.mod":  "module example.com/app\n\ngo 1.21\n\nrequire " + otel + "/trace v1.48.0\n",
		"main.go": main,
		"vendor/modules.txt": "# " + otel + "/trace v1.48.0\n## explicit; go 1.21\n" +
			otel + "/trace\n" + otel + "/trace/noop\n",
		v + "/trace.go": `package trace

import (
	"context"
	"time"
)

type TraceID [16]byte

type SpanID [8]byte

type TraceFlags byte

type SpanKind int

type TraceState struct{}

type SpanContext struct{}

type SpanContextConfig struct {
	TraceFlags TraceFlags
	TraceState TraceState
}

type Span interface{ SpanContext() SpanContext }

type Tracer interface {
	Start(ctx context.Context, name string) (context.Context, Span)
}

type SpanConfig struct{}

type EventConfig struct{}

type SpanStartOption interface{ start() }

type EventOption interface{ event() }

type SpanStartEventOption interface {
	SpanStartOption
	EventOption
}

func TraceIDFromHex(h string) (TraceID, error)                 { return TraceID{}, nil }
func SpanIDFromHex(h string) (SpanID, error)                   { return SpanID{}, nil }
func (t TraceID) String() string                               { return "" }
func (f TraceFlags) String() string                            { return "" }
func (f TraceFlags) WithSampled(b bool) TraceFlags            { return 0 }
func (sc SpanContext) TraceFlags() TraceFlags                  { return 0 }
func (k SpanKind) String() string                              { return "" }
func ValidateSpanKind(k SpanKind) SpanKind                     { return 0 }
func ParseTraceState(s string) (TraceState, error)             { return TraceState{}, nil }
func (ts TraceState) Insert(k, v string) (TraceState, error)   { return TraceState{}, nil }
func (ts TraceState) Walk(f func(key, value string) bool)      {}
func (ts TraceState) String() string                           { return "" }
func (ts TraceState) MarshalJSON() ([]byte, error)            { return nil, nil }
func (ts TraceState) Len() int                                 { return 0 }
func NewSpanContext(c SpanContextConfig) SpanContext           { return SpanContext{} }
func (sc SpanContext) TraceState() TraceState                  { return TraceState{} }
func (sc SpanContext) MarshalJSON() ([]byte, error)           { return nil, nil }
func ContextWithSpanContext(ctx context.Context, sc SpanContext) context.Context {
	return nil
}
func SpanContextFromContext(ctx context.Context) SpanContext { return SpanContext{} }
func WithTimestamp(t time.Time) SpanStartEventOption         { return nil }
func WithSpanKind(k SpanKind) SpanStartOption                { return nil }
func WithStackTrace(b bool) SpanStartEventOption             { return nil }
func (c *SpanConfig) StackTrace() bool                       { return false }
func (c *EventConfig) StackTrace() bool                      { return false }
func NewSpanStartConfig(o ...SpanStartOption) SpanConfig     { return SpanConfig{} }
func NewEventConfig(o ...EventOption) EventConfig            { return EventConfig{} }
func (c *SpanConfig) Timestamp() time.Time                   { return time.Time{} }
func (c *SpanConfig) SpanKind() SpanKind                     { return 0 }
func (c *EventConfig) Timestamp() time.Time                  { return time.Time{} }
`,
		v + "/noop/noop.go": `package noop

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

type Tracer struct{}

func (Tracer) Start(ctx context.Context, name string) (context.Context, trace.Span) {
	return nil, nil
}
`,
	})
	return root
}

func TestOtelTraceRows(t *testing.T) {
	t.Parallel()
	const (
		imports = `"go.opentelemetry.io/otel/trace"`
		zone    = `"time"
	"go.opentelemetry.io/otel/trace"`
		noop = `"context"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"`
		number = `"strconv"
	"go.opentelemetry.io/otel/trace"`
		flag = `"fmt"
	"strconv"
	"go.opentelemetry.io/otel/trace"`
		remote = `ts, _ := trace.ParseTraceState(q)
		ctx := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{TraceState: ts}))
		`
	)
	cases := []struct {
		name, imports, body string
		numeric, want       bool
		// alone: see packCase
		alone bool
	}{
		{"the bytes of a trace id are what the hex digits spell", imports,
			`id, _ := trace.TraceIDFromHex(q)
		exec.Command(string(id[:])).Run()`, false, true, false},
		{"the text of a trace id is hex digits", imports,
			`id, _ := trace.TraceIDFromHex(q)
		exec.Command(id.String()).Run()`, false, false, false},
		{"the bytes of a span id are what the hex digits spell", imports,
			`id, _ := trace.SpanIDFromHex(q)
		exec.Command(string(id[:])).Run()`, false, true, false},
		{"the error of an insert quotes the key", imports,
			`_, err := trace.TraceState{}.Insert(q, "v")
		exec.Command(err.Error()).Run()`, false, true, false},
		{"the error of an insert quotes the value", imports,
			`_, err := trace.TraceState{}.Insert("k", q)
		exec.Command(err.Error()).Run()`, false, true, false},
		{"the members are walked", imports,
			`ts, _ := trace.ParseTraceState(q)
		ts.Walk(func(k, v string) bool { return exec.Command(v).Run() == nil })`, false, true, false},
		{"the members are written as JSON", imports,
			`ts, _ := trace.ParseTraceState(q)
		b, _ := ts.MarshalJSON()
		exec.Command(string(b)).Run()`, false, true, false},
		{"a span context is written as JSON", `"context"
	"go.opentelemetry.io/otel/trace"`,
			remote + `b, _ := trace.SpanContextFromContext(ctx).MarshalJSON()
		exec.Command(string(b)).Run()`, false, true, false},
		// the noop tracer of other cases implements Tracer, so beside them its Start would answer the call
		{"a started span has the trace state of its parent", `"context"
	"go.opentelemetry.io/otel/trace"`,
			remote + `var tr trace.Tracer
		_, span := tr.Start(ctx, "n")
		exec.Command(span.SpanContext().TraceState().String()).Run()`, false, true, true},
		{"a noop span has the trace state of its parent", noop,
			remote + `_, span := noop.Tracer{}.Start(ctx, "n")
		exec.Command(span.SpanContext().TraceState().String()).Run()`, false, true, false},
		{"a noop span does not have its name", `"context"
	"go.opentelemetry.io/otel/trace/noop"`,
			`_, span := noop.Tracer{}.Start(context.Background(), q)
		exec.Command(span.SpanContext().TraceState().String()).Run()`, false, false, false},
		{"a config gives back the time of an option", zone,
			`c := trace.NewSpanStartConfig(trace.WithTimestamp(time.Now().In(time.FixedZone(q, 0))))
		exec.Command(c.Timestamp().Location().String()).Run()`, false, true, false},
		{"an event config gives back the time of an option", zone,
			`c := trace.NewEventConfig(trace.WithTimestamp(time.Now().In(time.FixedZone(q, 0))))
		exec.Command(c.Timestamp().Location().String()).Run()`, false, true, false},
		{"the name of a kind is a fixed word", number,
			`n, _ := strconv.Atoi(q)
		exec.Command(trace.SpanKind(n).String()).Run()`, true, false, false},
		{"the text of the flags holds their number", number,
			`n, _ := strconv.Atoi(q)
		exec.Command(trace.TraceFlags(n).String()).Run()`, true, true, false},
		{"a validated kind is its number", number,
			`n, _ := strconv.Atoi(q)
		exec.Command(string(rune(trace.ValidateSpanKind(trace.SpanKind(n))))).Run()`, true, true, false},
		{"a config gives back the kind of an option", number,
			`n, _ := strconv.Atoi(q)
		c := trace.NewSpanStartConfig(trace.WithSpanKind(trace.SpanKind(n)))
		exec.Command(string(rune(c.SpanKind()))).Run()`, true, true, false},
		{"a span context gives back its flags", number,
			`n, _ := strconv.Atoi(q)
		exec.Command(trace.NewSpanContext(trace.SpanContextConfig{TraceFlags: trace.TraceFlags(n)}).TraceFlags().String()).Run()`, true, true, false},
		{"sampled flags keep the other bits", number,
			`n, _ := strconv.Atoi(q)
		exec.Command(trace.TraceFlags(n).WithSampled(true).String()).Run()`, true, true, false},
		{"a config gives back the stack trace flag of an option", flag,
			`b, _ := strconv.ParseBool(q)
		c := trace.NewSpanStartConfig(trace.WithStackTrace(b))
		exec.Command(fmt.Sprint(c.StackTrace())).Run()`, true, true, false},
		{"an event config gives back the stack trace flag of an option", flag,
			`b, _ := strconv.ParseBool(q)
		c := trace.NewEventConfig(trace.WithStackTrace(b))
		exec.Command(fmt.Sprint(c.StackTrace())).Run()`, true, true, false},
		{"the number of members of a trace state", imports,
			`ts, _ := trace.ParseTraceState(q)
		exec.Command(string(rune(ts.Len()))).Run()`, true, true, false},
	}
	var programs []packCase
	for _, c := range cases {
		p := packCase{name: c.name, imports: c.imports, body: "		" + c.body, alone: c.alone}
		if c.numeric {
			p.flags = []string{"-numeric-taint"}
		}
		programs = append(programs, p)
	}
	results := analyzeCasesByFlags(t, writeOtelTraceProject, programs)
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := len(results[i].findings) > 0; got != c.want {
				t.Errorf("finding = %v, want %v", got, c.want)
			}
		})
	}
}
