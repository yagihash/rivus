package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// writeOtelMetricProject is a program that vendors stubs of the metric packages of OpenTelemetry Go. The bodies of the stubs
// drop every value and call no function, so a finding comes from the rows of the pack.
func writeOtelMetricProject(t *testing.T, main string) string {
	t.Helper()
	root := t.TempDir()
	const otel = "go.opentelemetry.io/otel/metric"
	writeTree(t, root, map[string]string{
		"go.mod":  "module example.com/app\n\ngo 1.21\n\nrequire " + otel + " v1.48.0\n",
		"main.go": main,
		"vendor/modules.txt": "# " + otel + " v1.48.0\n## explicit; go 1.21\n" +
			otel + "\n" + otel + "/noop\n",
		"vendor/" + otel + "/metric.go": `package metric

import "context"

type Option interface{ opt() }

func WithDescription(s string) Option { return nil }

type Meter interface {
	Int64Counter(name string, opts ...Option) (Int64Counter, error)
	Int64UpDownCounter(name string, opts ...Option) (Int64UpDownCounter, error)
	Int64Histogram(name string, opts ...Option) (Int64Histogram, error)
	Int64Gauge(name string, opts ...Option) (Int64Gauge, error)
	Int64ObservableCounter(name string, opts ...Option) (Int64ObservableCounter, error)
	Int64ObservableUpDownCounter(name string, opts ...Option) (Int64ObservableUpDownCounter, error)
	Int64ObservableGauge(name string, opts ...Option) (Int64ObservableGauge, error)
	Float64Counter(name string, opts ...Option) (Float64Counter, error)
	Float64UpDownCounter(name string, opts ...Option) (Float64UpDownCounter, error)
	Float64Histogram(name string, opts ...Option) (Float64Histogram, error)
	Float64Gauge(name string, opts ...Option) (Float64Gauge, error)
	Float64ObservableCounter(name string, opts ...Option) (Float64ObservableCounter, error)
	Float64ObservableUpDownCounter(name string, opts ...Option) (Float64ObservableUpDownCounter, error)
	Float64ObservableGauge(name string, opts ...Option) (Float64ObservableGauge, error)
	RegisterCallback(f Callback, insts ...Observable) (Registration, error)
}

type Callback func(context.Context) error

type Observable interface{ observable() }

type Registration interface{ Unregister() error }

type Int64Counter interface{ Enabled(context.Context) bool }

type Int64UpDownCounter interface{ Enabled(context.Context) bool }

type Int64Histogram interface{ Enabled(context.Context) bool }

type Int64Gauge interface{ Enabled(context.Context) bool }

type Int64ObservableCounter interface{ observable() }

type Int64ObservableUpDownCounter interface{ observable() }

type Int64ObservableGauge interface{ observable() }

type Float64Counter interface{ Enabled(context.Context) bool }

type Float64UpDownCounter interface{ Enabled(context.Context) bool }

type Float64Histogram interface{ Enabled(context.Context) bool }

type Float64Gauge interface{ Enabled(context.Context) bool }

type Float64ObservableCounter interface{ observable() }

type Float64ObservableUpDownCounter interface{ observable() }

type Float64ObservableGauge interface{ observable() }

type Int64Observer interface{ Observe(v int64, opts ...Option) }

type Float64Observer interface{ Observe(v float64, opts ...Option) }

type AddConfig struct{}

func NewAddConfig(o ...Option) AddConfig { return AddConfig{} }

func (c AddConfig) Attributes() []any { return nil }

type ObserveConfig struct{}

func NewObserveConfig(o ...Option) ObserveConfig { return ObserveConfig{} }

func (c ObserveConfig) Attributes() []any { return nil }

type RecordConfig struct{}

func NewRecordConfig(o ...Option) RecordConfig { return RecordConfig{} }

func (c RecordConfig) Attributes() []any { return nil }

type Int64CounterConfig struct{}

func NewInt64CounterConfig(o ...Option) Int64CounterConfig { return Int64CounterConfig{} }

func (c Int64CounterConfig) Description() string { return "" }

func (c Int64CounterConfig) Unit() string { return "" }

type Int64UpDownCounterConfig struct{}

func NewInt64UpDownCounterConfig(o ...Option) Int64UpDownCounterConfig { return Int64UpDownCounterConfig{} }

func (c Int64UpDownCounterConfig) Description() string { return "" }

func (c Int64UpDownCounterConfig) Unit() string { return "" }

type Int64HistogramConfig struct{}

func NewInt64HistogramConfig(o ...Option) Int64HistogramConfig { return Int64HistogramConfig{} }

func (c Int64HistogramConfig) Description() string { return "" }

func (c Int64HistogramConfig) Unit() string { return "" }

func (c Int64HistogramConfig) ExplicitBucketBoundaries() []float64 { return nil }

type Int64GaugeConfig struct{}

func NewInt64GaugeConfig(o ...Option) Int64GaugeConfig { return Int64GaugeConfig{} }

func (c Int64GaugeConfig) Description() string { return "" }

func (c Int64GaugeConfig) Unit() string { return "" }

type Int64ObservableCounterConfig struct{}

func NewInt64ObservableCounterConfig(o ...Option) Int64ObservableCounterConfig { return Int64ObservableCounterConfig{} }

func (c Int64ObservableCounterConfig) Description() string { return "" }

func (c Int64ObservableCounterConfig) Unit() string { return "" }

func (c Int64ObservableCounterConfig) Callbacks() []any { return nil }

type Int64ObservableUpDownCounterConfig struct{}

func NewInt64ObservableUpDownCounterConfig(o ...Option) Int64ObservableUpDownCounterConfig { return Int64ObservableUpDownCounterConfig{} }

func (c Int64ObservableUpDownCounterConfig) Description() string { return "" }

func (c Int64ObservableUpDownCounterConfig) Unit() string { return "" }

func (c Int64ObservableUpDownCounterConfig) Callbacks() []any { return nil }

type Int64ObservableGaugeConfig struct{}

func NewInt64ObservableGaugeConfig(o ...Option) Int64ObservableGaugeConfig { return Int64ObservableGaugeConfig{} }

func (c Int64ObservableGaugeConfig) Description() string { return "" }

func (c Int64ObservableGaugeConfig) Unit() string { return "" }

func (c Int64ObservableGaugeConfig) Callbacks() []any { return nil }

type Float64CounterConfig struct{}

func NewFloat64CounterConfig(o ...Option) Float64CounterConfig { return Float64CounterConfig{} }

func (c Float64CounterConfig) Description() string { return "" }

func (c Float64CounterConfig) Unit() string { return "" }

type Float64UpDownCounterConfig struct{}

func NewFloat64UpDownCounterConfig(o ...Option) Float64UpDownCounterConfig { return Float64UpDownCounterConfig{} }

func (c Float64UpDownCounterConfig) Description() string { return "" }

func (c Float64UpDownCounterConfig) Unit() string { return "" }

type Float64HistogramConfig struct{}

func NewFloat64HistogramConfig(o ...Option) Float64HistogramConfig { return Float64HistogramConfig{} }

func (c Float64HistogramConfig) Description() string { return "" }

func (c Float64HistogramConfig) Unit() string { return "" }

func (c Float64HistogramConfig) ExplicitBucketBoundaries() []float64 { return nil }

type Float64GaugeConfig struct{}

func NewFloat64GaugeConfig(o ...Option) Float64GaugeConfig { return Float64GaugeConfig{} }

func (c Float64GaugeConfig) Description() string { return "" }

func (c Float64GaugeConfig) Unit() string { return "" }

type Float64ObservableCounterConfig struct{}

func NewFloat64ObservableCounterConfig(o ...Option) Float64ObservableCounterConfig { return Float64ObservableCounterConfig{} }

func (c Float64ObservableCounterConfig) Description() string { return "" }

func (c Float64ObservableCounterConfig) Unit() string { return "" }

func (c Float64ObservableCounterConfig) Callbacks() []any { return nil }

type Float64ObservableUpDownCounterConfig struct{}

func NewFloat64ObservableUpDownCounterConfig(o ...Option) Float64ObservableUpDownCounterConfig { return Float64ObservableUpDownCounterConfig{} }

func (c Float64ObservableUpDownCounterConfig) Description() string { return "" }

func (c Float64ObservableUpDownCounterConfig) Unit() string { return "" }

func (c Float64ObservableUpDownCounterConfig) Callbacks() []any { return nil }

type Float64ObservableGaugeConfig struct{}

func NewFloat64ObservableGaugeConfig(o ...Option) Float64ObservableGaugeConfig { return Float64ObservableGaugeConfig{} }

func (c Float64ObservableGaugeConfig) Description() string { return "" }

func (c Float64ObservableGaugeConfig) Unit() string { return "" }

func (c Float64ObservableGaugeConfig) Callbacks() []any { return nil }

type MeterConfig struct{}

func NewMeterConfig(o ...Option) MeterConfig { return MeterConfig{} }

func (c MeterConfig) InstrumentationAttributes() []any { return nil }

func (c MeterConfig) InstrumentationVersion() string { return "" }

func (c MeterConfig) SchemaURL() string { return "" }

`,
		"vendor/" + otel + "/noop/noop.go": `package noop

import "context"

type Float64Counter struct{}

func (Float64Counter) Add(context.Context, float64) {}

func (Float64Counter) Enabled(context.Context) bool { return false }

type Float64Gauge struct{}

func (Float64Gauge) Record(context.Context, float64) {}

func (Float64Gauge) Enabled(context.Context) bool { return false }

type Float64Histogram struct{}

func (Float64Histogram) Record(context.Context, float64) {}

func (Float64Histogram) Enabled(context.Context) bool { return false }

type Float64UpDownCounter struct{}

func (Float64UpDownCounter) Add(context.Context, float64) {}

func (Float64UpDownCounter) Enabled(context.Context) bool { return false }

type Int64Counter struct{}

func (Int64Counter) Add(context.Context, int64) {}

func (Int64Counter) Enabled(context.Context) bool { return false }

type Int64Gauge struct{}

func (Int64Gauge) Record(context.Context, int64) {}

func (Int64Gauge) Enabled(context.Context) bool { return false }

type Float64Observer struct{}

func (Float64Observer) Observe(float64) {}
`,
	})
	return root
}

func checkOtelMetric(t *testing.T, imports, body string, want bool, row string, args ...string) {
	t.Helper()
	rep := analyzeAt(t, writeOtelMetricProject(t, otelMain(imports, "\t\t"+body)), args...)
	if got := len(rep.Findings) > 0; got != want {
		t.Errorf("finding = %v, want %v", got, want)
	}
	checkNotGuessed(t, rep, row)
}

// checkNotGuessed fails when the report says that the function of row was guessed for want of a row.
func checkNotGuessed(t *testing.T, rep *report.Report, row string) {
	t.Helper()
	for _, u := range rep.Uncertainties {
		// A call of an interface method with no implementation in the program says that a model would resolve it.
		missing := u.Kind == "unmodeled_library_call" ||
			u.Kind == "dynamic_dispatch" && strings.Contains(u.Detail, "a model for the interface method would resolve this")
		if missing && strings.HasSuffix(u.Symbol, row) {
			t.Errorf("%s has no row: its flows are guessed", u.Symbol)
		}
	}
}

// The error of a new instrument quotes its name, so that a name from a request reaches it; the instrument itself gives
// nothing back.
func TestOtelMetricCreatorRows(t *testing.T) {
	const imports = `"fmt"
	"go.opentelemetry.io/otel/metric"`
	const meter = "var meter metric.Meter\n\t\t"
	for _, c := range []string{
		"Int64Counter",
		"Int64UpDownCounter",
		"Int64Histogram",
		"Int64Gauge",
		"Int64ObservableCounter",
		"Int64ObservableUpDownCounter",
		"Int64ObservableGauge",
		"Float64Counter",
		"Float64UpDownCounter",
		"Float64Histogram",
		"Float64Gauge",
		"Float64ObservableCounter",
		"Float64ObservableUpDownCounter",
		"Float64ObservableGauge",
	} {
		t.Run("the error of "+c, func(t *testing.T) {
			checkOtelMetric(t, `"go.opentelemetry.io/otel/metric"`,
				meter+"_, err := meter."+c+"(q)\n\t\texec.Command(err.Error()).Run()", true, ")."+c)
		})
		t.Run("the instrument of "+c, func(t *testing.T) {
			checkOtelMetric(t, imports,
				meter+"i, _ := meter."+c+"(q)\n\t\texec.Command(fmt.Sprint(i)).Run()", false, ")."+c)
		})
	}
	t.Run("the error of a registration names the instrument", func(t *testing.T) {
		checkOtelMetric(t, `"go.opentelemetry.io/otel/metric"`,
			meter+`_, err := meter.RegisterCallback(nil, struct {
			metric.Int64ObservableCounter
			name string
		}{name: q})
		exec.Command(err.Error()).Run()`, true, ").RegisterCallback")
	})
	t.Run("a number in the name of an instrument", func(t *testing.T) {
		checkOtelMetric(t, `"strconv"
	"go.opentelemetry.io/otel/metric"`,
			meter+`n, _ := strconv.Atoi(q)
		_, err := meter.Int64Counter(strconv.Itoa(n))
		exec.Command(err.Error()).Run()`, true, ").Int64Counter", "-numeric-taint")
	})
}

// The accessors of a config give back what it holds.
func TestOtelMetricConfigRows(t *testing.T) {
	cases := []struct{ config, method string }{
		{"AddConfig", "Attributes"},
		{"ObserveConfig", "Attributes"},
		{"RecordConfig", "Attributes"},
		{"Int64CounterConfig", "Description"},
		{"Int64CounterConfig", "Unit"},
		{"Int64UpDownCounterConfig", "Description"},
		{"Int64UpDownCounterConfig", "Unit"},
		{"Int64HistogramConfig", "Description"},
		{"Int64HistogramConfig", "Unit"},
		{"Int64HistogramConfig", "ExplicitBucketBoundaries"},
		{"Int64GaugeConfig", "Description"},
		{"Int64GaugeConfig", "Unit"},
		{"Int64ObservableCounterConfig", "Description"},
		{"Int64ObservableCounterConfig", "Unit"},
		{"Int64ObservableCounterConfig", "Callbacks"},
		{"Int64ObservableUpDownCounterConfig", "Description"},
		{"Int64ObservableUpDownCounterConfig", "Unit"},
		{"Int64ObservableUpDownCounterConfig", "Callbacks"},
		{"Int64ObservableGaugeConfig", "Description"},
		{"Int64ObservableGaugeConfig", "Unit"},
		{"Int64ObservableGaugeConfig", "Callbacks"},
		{"Float64CounterConfig", "Description"},
		{"Float64CounterConfig", "Unit"},
		{"Float64UpDownCounterConfig", "Description"},
		{"Float64UpDownCounterConfig", "Unit"},
		{"Float64HistogramConfig", "Description"},
		{"Float64HistogramConfig", "Unit"},
		{"Float64HistogramConfig", "ExplicitBucketBoundaries"},
		{"Float64GaugeConfig", "Description"},
		{"Float64GaugeConfig", "Unit"},
		{"Float64ObservableCounterConfig", "Description"},
		{"Float64ObservableCounterConfig", "Unit"},
		{"Float64ObservableCounterConfig", "Callbacks"},
		{"Float64ObservableUpDownCounterConfig", "Description"},
		{"Float64ObservableUpDownCounterConfig", "Unit"},
		{"Float64ObservableUpDownCounterConfig", "Callbacks"},
		{"Float64ObservableGaugeConfig", "Description"},
		{"Float64ObservableGaugeConfig", "Unit"},
		{"Float64ObservableGaugeConfig", "Callbacks"},
		{"MeterConfig", "InstrumentationAttributes"},
		{"MeterConfig", "InstrumentationVersion"},
		{"MeterConfig", "SchemaURL"},
	}
	for _, c := range cases {
		for _, numeric := range []bool{false, true} {
			name, args := c.config+"."+c.method, []string{}
			if numeric {
				name, args = name+" with numeric taint", []string{"-numeric-taint"}
			}
			t.Run(name, func(t *testing.T) {
				checkOtelMetric(t, `"fmt"
	"go.opentelemetry.io/otel/metric"`,
					"cfg := metric.New"+c.config+"(metric.WithDescription(q))\n\t\texec.Command(fmt.Sprint(cfg."+c.method+"())).Run()",
					true, "."+c.config+")."+c.method, args...)
			})
		}
	}
}

// What is given to an instrument goes to the backend, and Enabled says nothing of its context; the noop bodies are empty.
// The same context does reach a sink when the program reads it.
func TestOtelMetricPureRows(t *testing.T) {
	const imports = `"context"
	"fmt"
	"go.opentelemetry.io/otel/metric"`
	const noop = `"context"
	"fmt"
	"go.opentelemetry.io/otel/metric/noop"`
	const ctx = "type key struct{}\n\t\tctx := context.WithValue(r.Context(), key{}, q)\n\t\t"
	t.Run("the context is read", func(t *testing.T) {
		checkOtelMetric(t, `"context"
	"fmt"`, ctx+"exec.Command(fmt.Sprint(ctx.Value(key{}))).Run()", true, "-")
	})
	t.Run("Enabled of Int64Counter", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Int64Counter\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Int64Counter).Enabled", "-numeric-taint")
	})
	t.Run("Enabled of Int64UpDownCounter", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Int64UpDownCounter\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Int64UpDownCounter).Enabled", "-numeric-taint")
	})
	t.Run("Enabled of Int64Histogram", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Int64Histogram\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Int64Histogram).Enabled", "-numeric-taint")
	})
	t.Run("Enabled of Int64Gauge", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Int64Gauge\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Int64Gauge).Enabled", "-numeric-taint")
	})
	t.Run("Observe of Int64Observer", func(t *testing.T) {
		checkOtelMetric(t, `"go.opentelemetry.io/otel/metric"`,
			"var o metric.Int64Observer\n\t\to.Observe(1, metric.WithDescription(q))\n\t\texec.Command(q).Run()", true, ".Int64Observer).Observe")
	})
	t.Run("Enabled of Float64Counter", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Float64Counter\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Float64Counter).Enabled", "-numeric-taint")
	})
	t.Run("Enabled of Float64UpDownCounter", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Float64UpDownCounter\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Float64UpDownCounter).Enabled", "-numeric-taint")
	})
	t.Run("Enabled of Float64Histogram", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Float64Histogram\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Float64Histogram).Enabled", "-numeric-taint")
	})
	t.Run("Enabled of Float64Gauge", func(t *testing.T) {
		checkOtelMetric(t, imports, ctx+"var i metric.Float64Gauge\n\t\texec.Command(fmt.Sprint(i.Enabled(ctx))).Run()", false, ".Float64Gauge).Enabled", "-numeric-taint")
	})
	t.Run("Observe of Float64Observer", func(t *testing.T) {
		checkOtelMetric(t, `"go.opentelemetry.io/otel/metric"`,
			"var o metric.Float64Observer\n\t\to.Observe(1, metric.WithDescription(q))\n\t\texec.Command(q).Run()", true, ".Float64Observer).Observe")
	})
	t.Run("a noop Float64Counter", func(t *testing.T) {
		checkOtelMetric(t, noop, ctx+"noop.Float64Counter{}.Add(ctx, 1)\n\t\texec.Command(fmt.Sprint(noop.Float64Counter{}.Enabled(ctx))).Run()", false, ".Float64Counter).Enabled", "-numeric-taint")
		checkOtelMetric(t, `"context"
	"go.opentelemetry.io/otel/metric/noop"`, ctx+"noop.Float64Counter{}.Add(ctx, 1)\n\t\texec.Command(q).Run()", true, ".Float64Counter).Add")
	})
	t.Run("a noop Float64Gauge", func(t *testing.T) {
		checkOtelMetric(t, noop, ctx+"noop.Float64Gauge{}.Record(ctx, 1)\n\t\texec.Command(fmt.Sprint(noop.Float64Gauge{}.Enabled(ctx))).Run()", false, ".Float64Gauge).Enabled", "-numeric-taint")
		checkOtelMetric(t, `"context"
	"go.opentelemetry.io/otel/metric/noop"`, ctx+"noop.Float64Gauge{}.Record(ctx, 1)\n\t\texec.Command(q).Run()", true, ".Float64Gauge).Record")
	})
	t.Run("a noop Float64Histogram", func(t *testing.T) {
		checkOtelMetric(t, noop, ctx+"noop.Float64Histogram{}.Record(ctx, 1)\n\t\texec.Command(fmt.Sprint(noop.Float64Histogram{}.Enabled(ctx))).Run()", false, ".Float64Histogram).Enabled", "-numeric-taint")
		checkOtelMetric(t, `"context"
	"go.opentelemetry.io/otel/metric/noop"`, ctx+"noop.Float64Histogram{}.Record(ctx, 1)\n\t\texec.Command(q).Run()", true, ".Float64Histogram).Record")
	})
	t.Run("a noop Float64UpDownCounter", func(t *testing.T) {
		checkOtelMetric(t, noop, ctx+"noop.Float64UpDownCounter{}.Add(ctx, 1)\n\t\texec.Command(fmt.Sprint(noop.Float64UpDownCounter{}.Enabled(ctx))).Run()", false, ".Float64UpDownCounter).Enabled", "-numeric-taint")
		checkOtelMetric(t, `"context"
	"go.opentelemetry.io/otel/metric/noop"`, ctx+"noop.Float64UpDownCounter{}.Add(ctx, 1)\n\t\texec.Command(q).Run()", true, ".Float64UpDownCounter).Add")
	})
	t.Run("a noop Int64Counter", func(t *testing.T) {
		checkOtelMetric(t, noop, ctx+"noop.Int64Counter{}.Add(ctx, 1)\n\t\texec.Command(fmt.Sprint(noop.Int64Counter{}.Enabled(ctx))).Run()", false, ".Int64Counter).Enabled", "-numeric-taint")
		checkOtelMetric(t, `"context"
	"go.opentelemetry.io/otel/metric/noop"`, ctx+"noop.Int64Counter{}.Add(ctx, 1)\n\t\texec.Command(q).Run()", true, ".Int64Counter).Add")
	})
	t.Run("a noop Int64Gauge", func(t *testing.T) {
		checkOtelMetric(t, noop, ctx+"noop.Int64Gauge{}.Record(ctx, 1)\n\t\texec.Command(fmt.Sprint(noop.Int64Gauge{}.Enabled(ctx))).Run()", false, ".Int64Gauge).Enabled", "-numeric-taint")
		checkOtelMetric(t, `"context"
	"go.opentelemetry.io/otel/metric/noop"`, ctx+"noop.Int64Gauge{}.Record(ctx, 1)\n\t\texec.Command(q).Run()", true, ".Int64Gauge).Record")
	})
	t.Run("a noop Float64Observer", func(t *testing.T) {
		checkOtelMetric(t, `"go.opentelemetry.io/otel/metric/noop"`,
			"noop.Float64Observer{}.Observe(1)\n\t\texec.Command(q).Run()", true, ".Float64Observer).Observe")
	})
}
