package main

import (
	"strings"
	"testing"
)

// writeOtelProject is a program that vendors stubs of the OpenTelemetry modules. The bodies of the stubs do the opposite of
// what the shipped rows say (a function that carries a value drops it, one that only sends keeps it where the program reads
// it back, one that calls a callback does not), so a finding tells whether the rows or the bodies were used.
func writeOtelProject(t *testing.T, version, contrib, main string) string {
	t.Helper()
	root := t.TempDir()
	const (
		otel     = "go.opentelemetry.io/otel"
		otelhttp = "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
		zipkin   = otel + "/exporters/zipkin"
	)
	modules := []struct {
		path, version string
		packages      []string
	}{
		{otel, version, []string{otel + "/attribute", otel + "/baggage"}},
		{otel + "/log", version, []string{otel + "/log"}},
		{otel + "/metric", version, []string{otel + "/metric"}},
		{otel + "/trace", version, []string{otel + "/trace"}},
		{otelhttp, contrib, []string{otelhttp}},
		{otel + "/sdk", version, []string{otel + "/sdk/resource"}},
		{zipkin, version, []string{zipkin}},
	}
	var require, vendored strings.Builder
	for _, m := range modules {
		require.WriteString("\t" + m.path + " " + m.version + "\n")
		vendored.WriteString("# " + m.path + " " + m.version + "\n## explicit; go 1.21\n" + strings.Join(m.packages, "\n") + "\n")
	}
	v := "vendor/"
	writeTree(t, root, map[string]string{
		"go.mod":             "module example.com/app\n\ngo 1.21\n\nrequire (\n" + require.String() + ")\n",
		"vendor/modules.txt": vendored.String(),
		v + otel + "/attribute/attribute.go": `package attribute

type KeyValue struct{ V string }

func String(k, v string) KeyValue { return KeyValue{} }
`,
		v + otel + "/baggage/baggage.go": `package baggage

import "context"

type Member struct{ v string }

type Baggage struct{ m Member }

func NewMemberRaw(k, v string) (Member, error)                        { return Member{}, nil }
func New(m ...Member) (Baggage, error)                                { return Baggage{}, nil }
func ContextWithBaggage(ctx context.Context, b Baggage) context.Context { return ctx }
func FromContext(ctx context.Context) Baggage                         { return Baggage{} }
func (b Baggage) Member(k string) Member                              { return Member{} }
func (m Member) Value() string                                        { return "" }
`,
		v + otel + "/trace/trace.go": `package trace

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
)

var last string

type Span interface{ SetAttributes(kv ...attribute.KeyValue) }

type span struct{}

func (span) SetAttributes(kv ...attribute.KeyValue) { last = kv[0].V }

func SpanFromContext(ctx context.Context) Span { return span{} }

func Last() string { return last }

type TracerConfig struct{ v string }

type TracerOption func(*TracerConfig)

func NewTracerConfig(o ...TracerOption) TracerConfig   { return TracerConfig{} }
func (c *TracerConfig) InstrumentationVersion() string { return c.v }
func WithInstrumentationVersion(v string) TracerOption { return nil }
func (c *TracerConfig) SchemaURL() string               { return c.v }
func (c *TracerConfig) InstrumentationAttributes() string { return c.v }
func WithSchemaURL(v string) TracerOption                { return nil }
func WithInstrumentationAttributes(v string) TracerOption { return nil }
`,
		v + otel + "/metric/metric.go": `package metric

type Int64CounterConfig struct{ description, unit string }

type Int64CounterOption func(*Int64CounterConfig)

func NewInt64CounterConfig(o ...Int64CounterOption) Int64CounterConfig { return Int64CounterConfig{} }
func (c Int64CounterConfig) Description() string                        { return c.description }
func (c Int64CounterConfig) Unit() string                               { return c.unit }
func WithDescription(v string) Int64CounterOption                       { return nil }
func WithUnit(v string) Int64CounterOption                              { return nil }

type MeterConfig struct{ v string }

type MeterOption func(*MeterConfig)

func NewMeterConfig(o ...MeterOption) MeterConfig      { return MeterConfig{} }
func (c MeterConfig) InstrumentationVersion() string   { return c.v }
func (c MeterConfig) SchemaURL() string                { return c.v }
func (c MeterConfig) InstrumentationAttributes() string { return c.v }
func WithInstrumentationVersion(v string) MeterOption    { return nil }
func WithSchemaURL(v string) MeterOption                 { return nil }
func WithInstrumentationAttributes(v string) MeterOption { return nil }
`,
		v + otel + "/log/log.go": `package log

type KeyValue struct{ V string }

type Record struct{ kv []KeyValue }

func (r *Record) AddAttributes(kv ...KeyValue)      {}
func (r *Record) WalkAttributes(f func(KeyValue) bool) {}

type LoggerConfig struct{ v, url string }

type LoggerOption func(*LoggerConfig)

func NewLoggerConfig(o ...LoggerOption) LoggerConfig   { return LoggerConfig{} }
func (c LoggerConfig) InstrumentationVersion() string  { return c.v }
func (c LoggerConfig) SchemaURL() string               { return c.url }
func WithInstrumentationVersion(v string) LoggerOption { return nil }
func WithSchemaURL(v string) LoggerOption              { return nil }
func (c LoggerConfig) InstrumentationAttributes() string    { return c.v }
func WithInstrumentationAttributes(v string) LoggerOption   { return nil }
func WithInstrumentationAttributeSet(v string) LoggerOption { return nil }
`,
		v + otelhttp + "/otelhttp.go": `package otelhttp

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
)

type Labeler struct{ kv []attribute.KeyValue }

func LabelerFromContext(ctx context.Context) (*Labeler, bool) { return &Labeler{}, false }
func (l *Labeler) Add(kv ...attribute.KeyValue)              {}
func (l *Labeler) Get() []attribute.KeyValue                 { return nil }
`,
		v + otel + "/sdk/resource/resource.go": `package resource

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
)

type Option func()

type Resource struct{ kv []attribute.KeyValue }

func NewSchemaless(kv ...attribute.KeyValue) *Resource { return &Resource{} }
func (r *Resource) Attributes() []attribute.KeyValue   { return r.kv }
func WithSchemaURL(url string) Option                  { return nil }
func New(ctx context.Context, o ...Option) (*Resource, error) { return nil, nil }
func Merge(a, b *Resource) (*Resource, error)                { return nil, nil }

type Detector interface{}

func Detect(ctx context.Context, d ...Detector) (*Resource, error) { return nil, nil }
`,
		v + zipkin + "/model.go": `package zipkin

type Model struct{ Name string }

func SpanModels(names []string) []Model { return nil }

type Exporter struct{}

func New(collectorURL string) (*Exporter, error) { return nil, nil }
`,
		"main.go": main,
	})
	return root
}

func otelMain(imports, body string) string {
	return `package main

import (
	"net/http"
	"os/exec"
` + imports + `
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
` + body + `
	})
}
`
}

// The shipped OpenTelemetry packs stand for the bodies: a value is carried, a function that sends it to the backend ends it,
// and a callback given to the library is called.
func TestOtelReplacementPacks(t *testing.T) {
	t.Parallel()
	const (
		core    = "go/otel-replace"
		contrib = "go/otel-contrib-replace"
	)
	cases := []struct {
		name, imports, body string
		// whether there is a finding with the packs, and with the bodies read
		rows, bodies bool
	}{
		{
			name:    "baggage carries",
			imports: `"go.opentelemetry.io/otel/baggage"`,
			body: `		m, _ := baggage.NewMemberRaw("k", q)
		b, _ := baggage.New(m)
		ctx := baggage.ContextWithBaggage(r.Context(), b)
		exec.Command(baggage.FromContext(ctx).Member("k").Value()).Run()`,
			rows: true,
		},
		{
			name: "integration module carries",
			imports: `"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"`,
			body: `		l, _ := otelhttp.LabelerFromContext(r.Context())
		l.Add(attribute.String("k", q))
		exec.Command(l.Get()[0].V).Run()`,
			rows: true,
		},
		{
			name:    "a config of a logger gives back the version of an option",
			imports: `"go.opentelemetry.io/otel/log"`,
			body: `		c := log.NewLoggerConfig(log.WithInstrumentationVersion(q))
		exec.Command(c.InstrumentationVersion()).Run()`,
			rows: true,
		},
		{
			name:    "a config of a logger gives back the schema URL of an option",
			imports: `"go.opentelemetry.io/otel/log"`,
			body:    `		exec.Command(log.NewLoggerConfig(log.WithSchemaURL(q)).SchemaURL()).Run()`,
			rows:    true,
		},
		{
			name:    "a config of a tracer gives back the version of an option",
			imports: `"go.opentelemetry.io/otel/trace"`,
			body: `		c := trace.NewTracerConfig(trace.WithInstrumentationVersion(q))
		exec.Command(c.InstrumentationVersion()).Run()`,
			rows: true,
		},
		{
			name: "a resource keeps its attributes",
			imports: `"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"`,
			body: `		res := resource.NewSchemaless(attribute.String("k", q))
		exec.Command(res.Attributes()[0].V).Run()`,
			rows: true,
		},
		{
			name:    "zipkin models keep the names",
			imports: `"go.opentelemetry.io/otel/exporters/zipkin"`,
			body:    `		exec.Command(zipkin.SpanModels([]string{q})[0].Name).Run()`,
			rows:    true,
		},
		{
			name:    "the description of an instrument is read back",
			imports: `"go.opentelemetry.io/otel/metric"`,
			body: `		c := metric.NewInt64CounterConfig(metric.WithDescription(q))
		exec.Command(c.Description()).Run()`,
			rows: true,
		},
		{
			name:    "the unit of an instrument is read back",
			imports: `"go.opentelemetry.io/otel/metric"`,
			body: `		c := metric.NewInt64CounterConfig(metric.WithUnit(q))
		exec.Command(c.Unit()).Run()`,
			rows: true,
		},
		{
			name:    "the error of resource.New names the schema URL",
			imports: `"go.opentelemetry.io/otel/sdk/resource"`,
			body: `		_, err := resource.New(r.Context(), resource.WithSchemaURL(q))
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "the error of resource.Merge names the schema URL of its first resource",
			imports: `"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"`,
			body: `		a := resource.NewSchemaless(attribute.String("k", q))
		b := resource.NewSchemaless(attribute.String("k", "v"))
		_, err := resource.Merge(a, b)
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "the error of resource.Merge names the schema URL of its second resource",
			imports: `"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"`,
			body: `		a := resource.NewSchemaless(attribute.String("k", q))
		b := resource.NewSchemaless(attribute.String("k", "v"))
		_, err := resource.Merge(b, a)
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name:    "the error of resource.Detect names what a detector holds",
			imports: `"go.opentelemetry.io/otel/sdk/resource"`,
			body: `		_, err := resource.Detect(r.Context(), resource.Detector(q))
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name:    "the attributes of a logger come back",
			imports: `"go.opentelemetry.io/otel/log"`,
			body: `		c := log.NewLoggerConfig(log.WithInstrumentationAttributes(q))
		exec.Command(c.InstrumentationAttributes()).Run()`,
			rows: true,
		},
		{
			name:    "the attribute set of a logger comes back",
			imports: `"go.opentelemetry.io/otel/log"`,
			body: `		c := log.NewLoggerConfig(log.WithInstrumentationAttributeSet(q))
		exec.Command(c.InstrumentationAttributes()).Run()`,
			rows: true,
		},
		{
			name:    "the schema URL of a tracer comes back",
			imports: `"go.opentelemetry.io/otel/trace"`,
			body: `		c := trace.NewTracerConfig(trace.WithSchemaURL(q))
		exec.Command(c.SchemaURL()).Run()`,
			rows: true,
		},
		{
			name:    "the attributes of a tracer come back",
			imports: `"go.opentelemetry.io/otel/trace"`,
			body: `		c := trace.NewTracerConfig(trace.WithInstrumentationAttributes(q))
		exec.Command(c.InstrumentationAttributes()).Run()`,
			rows: true,
		},
		{
			name:    "the version of a meter comes back",
			imports: `"go.opentelemetry.io/otel/metric"`,
			body: `		c := metric.NewMeterConfig(metric.WithInstrumentationVersion(q))
		exec.Command(c.InstrumentationVersion()).Run()`,
			rows: true,
		},
		{
			name:    "the schema URL of a meter comes back",
			imports: `"go.opentelemetry.io/otel/metric"`,
			body: `		c := metric.NewMeterConfig(metric.WithSchemaURL(q))
		exec.Command(c.SchemaURL()).Run()`,
			rows: true,
		},
		{
			name:    "the attributes of a meter come back",
			imports: `"go.opentelemetry.io/otel/metric"`,
			body: `		c := metric.NewMeterConfig(metric.WithInstrumentationAttributes(q))
		exec.Command(c.InstrumentationAttributes()).Run()`,
			rows: true,
		},
		{
			name:    "a zipkin URL in the error of New",
			imports: `"go.opentelemetry.io/otel/exporters/zipkin"`,
			body: `		_, err := zipkin.New(q)
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "a span ends the value",
			imports: `"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"`,
			body: `		trace.SpanFromContext(r.Context()).SetAttributes(attribute.KeyValue{V: q})
		exec.Command(trace.Last()).Run()`,
			bodies: true,
		},
		{
			name:    "a callback is called",
			imports: `"go.opentelemetry.io/otel/log"`,
			body: `		var rec log.Record
		rec.AddAttributes(log.KeyValue{V: q})
		rec.WalkAttributes(func(kv log.KeyValue) bool {
			return exec.Command(kv.V).Run() == nil
		})`,
			rows: true,
		},
	}
	write := func(t *testing.T, main string) string { return writeOtelProject(t, "v1.48.0", "v0.73.0", main) }
	var programs []packCase
	for _, c := range cases {
		programs = append(programs, packCase{name: c.name, imports: c.imports, body: c.body})
	}
	results := analyzeCases(t, write, programs, nil,
		[]string{"-rules-exclude", "builtin:otel-replace", "-rules-exclude", "builtin:otel-contrib-replace"})
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows, read := results[0][i], results[1][i]
			if got := len(rows.findings) > 0; got != c.rows {
				t.Errorf("with the packs: finding = %v, want %v", got, c.rows)
			}
			want := []string{core}
			if strings.Contains(c.imports, "otelhttp") {
				want = append(want, contrib)
			}
			for _, ref := range want {
				if l, not := packOf(rows.rep, ref); l == nil || l.BodiesReplaced == 0 {
					t.Errorf("%s: loaded = %+v, not loaded = %+v", ref, l, not)
				}
			}
			if got := len(read.findings) > 0; got != c.bodies {
				t.Errorf("with the bodies read: finding = %v, want %v", got, c.bodies)
			}
		})
	}
	t.Run("a program that does not use the library", func(t *testing.T) {
		dir := t.TempDir()
		writeTree(t, dir, map[string]string{
			"go.mod":  "module example.com/app\n\ngo 1.21\n",
			"main.go": otelMain("", "		exec.Command(q).Run()"),
		})
		rep := analyzeAt(t, dir)
		if len(rep.Findings) == 0 {
			t.Error("no finding")
		}
		if rep.Summary.Packs != nil {
			for _, ref := range []string{core, contrib} {
				if l, not := packOf(rep, ref); l != nil || not != nil {
					t.Errorf("%s: loaded = %+v, not loaded = %+v", ref, l, not)
				}
			}
		}
	})
}
