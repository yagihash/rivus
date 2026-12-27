package main

import (
	"testing"
)

// writeOtelSDKProject is a program that vendors stubs of the packages of the OpenTelemetry SDK. The bodies of the stubs
// drop every value and call no function, so a finding comes from the rows of the pack.
func writeOtelSDKProject(t *testing.T, main string) string {
	t.Helper()
	root := t.TempDir()
	const otel = "go.opentelemetry.io/otel"
	writeTree(t, root, map[string]string{
		"go.mod":  "module example.com/app\n\ngo 1.21\n\nrequire (\n\t" + otel + " v1.48.0\n\t" + otel + "/sdk v1.48.0\n\t" + otel + "/sdk/metric v1.48.0\n)\n",
		"main.go": main,
		"vendor/modules.txt": "# " + otel + " v1.48.0\n## explicit; go 1.21\n" + otel + "/attribute\n" +
			"# " + otel + "/sdk v1.48.0\n## explicit; go 1.21\n" + otel + "/sdk\n" + otel + "/sdk/resource\n" + otel + "/sdk/trace\n" + otel + "/sdk/trace/tracetest\n" +
			"# " + otel + "/sdk/metric v1.48.0\n## explicit; go 1.21\n" + otel + "/sdk/metric\n" + otel + "/sdk/metric/exemplar\n" + otel + "/sdk/metric/metricdata\n" + otel + "/sdk/metric/metricdata/metricdatatest\n",
		"vendor/" + otel + "/attribute/attribute.go": `package attribute

type KeyValue struct{}

func String(k, v string) KeyValue { return KeyValue{} }

type Encoder interface{ Encode([]KeyValue) string }
`,
		"vendor/" + otel + "/sdk/sdk.go": `package sdk

func Version() string { return "" }
`,
		"vendor/" + otel + "/sdk/metric/metric.go": `package metric

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/sdk/metric/exemplar"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
)

var _ exemplar.Filter

type Instrument struct{ Name string }

func (Instrument) IsEmpty() bool { return false }

type InstrumentKind uint8

func (InstrumentKind) String() string { return "" }

type Aggregation interface{ aggregation() }

type Option interface{ option() }

type Reader interface{ reader() }

type View func()

type Stream struct{ Name string }

func NewView(Instrument, Stream) View { return nil }

type MeterProvider struct{}

func NewMeterProvider(...Option) *MeterProvider { return nil }

func WithReader(Reader) Option { return nil }

func WithResource(*resource.Resource) Option { return nil }

func WithView(...View) Option { return nil }

type ManualReaderOption interface{ manual() }

type PeriodicReaderOption interface{ periodic() }

type ReaderOption interface {
	ManualReaderOption
	PeriodicReaderOption
}

type Exporter interface{ Flush() error }

type Producer interface{ Produce() }

type TemporalitySelector func(InstrumentKind) metricdata.Temporality

type AggregationSelector func(InstrumentKind) Aggregation

type CardinalityLimitSelector func(InstrumentKind) (int, bool)

type ManualReader struct{}

func NewManualReader(...ManualReaderOption) *ManualReader { return nil }

func (*ManualReader) reader() {}

func (*ManualReader) Collect(context.Context, *metricdata.ResourceMetrics) error { return nil }

func (*ManualReader) MarshalLog() any { return nil }

func (*ManualReader) Shutdown(context.Context) error { return nil }

type PeriodicReader struct{}

func NewPeriodicReader(Exporter, ...PeriodicReaderOption) *PeriodicReader { return nil }

func (*PeriodicReader) reader() {}

func (*PeriodicReader) Collect(context.Context, *metricdata.ResourceMetrics) error { return nil }

func (*PeriodicReader) ForceFlush(context.Context) error { return nil }

func (*PeriodicReader) MarshalLog() any { return nil }

func (*PeriodicReader) Shutdown(context.Context) error { return nil }

func CumulativeTemporalitySelector(InstrumentKind) metricdata.Temporality { return 0 }

func DefaultTemporalitySelector(InstrumentKind) metricdata.Temporality { return 0 }

func DeltaTemporalitySelector(InstrumentKind) metricdata.Temporality { return 0 }

func LowMemoryTemporalitySelector(InstrumentKind) metricdata.Temporality { return 0 }

func DefaultAggregationSelector(InstrumentKind) Aggregation { return nil }

func DefaultExemplarReservoirProviderSelector(Aggregation) exemplar.ReservoirProvider { return nil }

func WithAggregationSelector(AggregationSelector) ManualReaderOption { return nil }

func WithCardinalityLimit(int) Option { return nil }

func WithCardinalityLimitSelector(CardinalityLimitSelector) ReaderOption { return nil }

func WithExemplarFilter(exemplar.Filter) Option { return nil }

func WithMaxExportBatchSize(int) PeriodicReaderOption { return nil }

func WithProducer(Producer) ReaderOption { return nil }

func WithTemporalitySelector(TemporalitySelector) ManualReaderOption { return nil }

func WithInterval(time.Duration) PeriodicReaderOption { return nil }

func WithTimeout(time.Duration) PeriodicReaderOption { return nil }
`,
		"vendor/" + otel + "/sdk/metric/exemplar/exemplar.go": `package exemplar

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
)

type Exemplar struct {
	Value   string
	TraceID []byte
}

type Reservoir interface{ reservoir() }

type ReservoirProvider func() Reservoir

type Filter func(context.Context) bool

type ValueType uint8

type Value struct{}

func NewValue[N int64 | float64](N) Value { return Value{} }

func (Value) Float64() float64 { return 0 }

func (Value) Int64() int64 { return 0 }

func (Value) Type() ValueType { return 0 }

type FixedSizeReservoir struct{}

func NewFixedSizeReservoir(int) *FixedSizeReservoir { return nil }

func (*FixedSizeReservoir) Offer(context.Context, time.Time, Value, []attribute.KeyValue) {}

func (*FixedSizeReservoir) Collect(*[]Exemplar) {}

type HistogramReservoir struct{}

func NewHistogramReservoir([]float64) *HistogramReservoir { return nil }

func (*HistogramReservoir) Offer(context.Context, time.Time, Value, []attribute.KeyValue) {}

func (*HistogramReservoir) Collect(*[]Exemplar) {}

func AlwaysOffFilter(context.Context) bool { return false }

func AlwaysOnFilter(context.Context) bool { return false }

func TraceBasedFilter(context.Context) bool { return false }

func FixedSizeReservoirProvider(int) ReservoirProvider { return nil }

func HistogramReservoirProvider([]float64) ReservoirProvider { return nil }
`,
		"vendor/" + otel + "/sdk/metric/metricdata/metricdata.go": `package metricdata

import "go.opentelemetry.io/otel/sdk/resource"

type ResourceMetrics struct {
	Resource     *resource.Resource
	ScopeMetrics []string
}

type Metrics struct{ Name string }

type Aggregation interface{ aggregation() }

type Temporality uint8

func (Temporality) MarshalText() ([]byte, error) { return nil, nil }

func (Temporality) String() string { return "" }

type Extrema[N int64 | float64] struct{}

func NewExtrema[N int64 | float64](N) Extrema[N] { return Extrema[N]{} }

func (e *Extrema[N]) MarshalJSON() ([]byte, error) { return nil, nil }

func (e Extrema[N]) MarshalText() ([]byte, error) { return nil, nil }

func (e Extrema[N]) Value() (v N, defined bool) { return v, false }
`,
		"vendor/" + otel + "/sdk/metric/metricdata/metricdatatest/metricdatatest.go": `package metricdatatest

import (
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type TestingT interface{ Error(...any) }

type Option interface{ option() }

type Datatypes interface{ metricdata.Metrics }

func AssertAggregationsEqual(TestingT, metricdata.Aggregation, metricdata.Aggregation, ...Option) bool { return false }

func AssertEqual[T Datatypes](TestingT, T, T, ...Option) bool { return false }

func AssertHasAttributes[T Datatypes](TestingT, T, ...attribute.KeyValue) bool { return false }

func IgnoreExemplars() Option { return nil }

func IgnoreTimestamp() Option { return nil }
`,
		"vendor/" + otel + "/sdk/resource/resource.go": `package resource

import (
	"go.opentelemetry.io/otel/attribute"
)

type Resource struct{}

type Distinct struct{ s string }

func NewSchemaless(...attribute.KeyValue) *Resource { return nil }

func NewWithAttributes(string, ...attribute.KeyValue) *Resource { return nil }

func (*Resource) Attributes() []attribute.KeyValue { return nil }

func (*Resource) Encoded(attribute.Encoder) string { return "" }

func (*Resource) Equal(*Resource) bool { return false }

func (*Resource) Equivalent() Distinct { return Distinct{} }

func (*Resource) Iter() []attribute.KeyValue { return nil }

func (*Resource) Len() int { return 0 }

func (*Resource) MarshalJSON() ([]byte, error) { return nil, nil }

func (*Resource) MarshalLog() any { return nil }

func (*Resource) SchemaURL() string { return "" }

func (*Resource) Set() *[]attribute.KeyValue { return nil }

func (*Resource) String() string { return "" }
`,
		"vendor/" + otel + "/sdk/trace/trace.go": `package trace

import "context"

type SpanProcessor interface{ OnEnd(ReadOnlySpan) }

type ReadOnlySpan interface{ Name() string }

type ReadWriteSpan interface {
	ReadOnlySpan
	SetName(string)
}

type TracerProvider struct{}

type TracerProviderOption interface{ option() }

type SpanExporter interface {
	ExportSpans(context.Context, []ReadOnlySpan) error
}

func NewTracerProvider(...TracerProviderOption) *TracerProvider { return nil }

func WithSpanProcessor(SpanProcessor) TracerProviderOption { return nil }

func WithSyncer(SpanExporter) TracerProviderOption { return nil }

type Tracer struct{}

type Span struct{}

func (*TracerProvider) Tracer(string) Tracer { return Tracer{} }

func (Tracer) Start(ctx context.Context, name string) (context.Context, Span) { return ctx, Span{} }

func (Span) End() {}

func (*TracerProvider) UnregisterSpanProcessor(SpanProcessor) {}
`,
		"vendor/" + otel + "/sdk/trace/tracetest/tracetest.go": `package tracetest

import (
	"context"

	"go.opentelemetry.io/otel/sdk/trace"
)

type InMemoryExporter struct{}

func (*InMemoryExporter) ExportSpans(context.Context, []trace.ReadOnlySpan) error { return nil }

func (*InMemoryExporter) GetSpans() SpanStubs { return nil }

func (*InMemoryExporter) Reset() {}

func (*InMemoryExporter) Shutdown(context.Context) error { return nil }

type NoopExporter struct{}

func (*NoopExporter) ExportSpans(context.Context, []trace.ReadOnlySpan) error { return nil }

func (*NoopExporter) Shutdown(context.Context) error { return nil }

type SpanRecorder struct{}

func (*SpanRecorder) Ended() []trace.ReadOnlySpan { return nil }

func (*SpanRecorder) ForceFlush(context.Context) error { return nil }

func (*SpanRecorder) OnEnd(trace.ReadOnlySpan) {}

func (*SpanRecorder) OnStart(context.Context, trace.ReadWriteSpan) {}

func (*SpanRecorder) Reset() {}

func (*SpanRecorder) Shutdown(context.Context) error { return nil }

func (*SpanRecorder) Started() []trace.ReadWriteSpan { return nil }

type SpanStub struct{ Name string }

type SpanStubs []SpanStub

func (SpanStub) Snapshot() trace.ReadOnlySpan { return nil }

func (SpanStubs) Snapshots() []trace.ReadOnlySpan { return nil }
`,
	})
	return root
}
