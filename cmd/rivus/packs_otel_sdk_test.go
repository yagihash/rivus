package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The names that the cases of the SDK's rows import, so that a case says only what its body uses.
var otelSDKImports = map[string]string{
	"attribute.":  `"go.opentelemetry.io/otel/attribute"`,
	"context.":    `"context"`,
	"exemplar.":   `"go.opentelemetry.io/otel/sdk/metric/exemplar"`,
	"fmt.":        `"fmt"`,
	"mdt.":        `mdt "go.opentelemetry.io/otel/sdk/metric/metricdata/metricdatatest"`,
	"metricdata.": `"go.opentelemetry.io/otel/sdk/metric/metricdata"`,
	"resource.":   `"go.opentelemetry.io/otel/sdk/resource"`,
	"sdk.":        `"go.opentelemetry.io/otel/sdk"`,
	"sdkmetric.":  `sdkmetric "go.opentelemetry.io/otel/sdk/metric"`,
	"sdktrace.":   `sdktrace "go.opentelemetry.io/otel/sdk/trace"`,
	"strconv.":    `"strconv"`,
	"time.":       `"time"`,
	"tracetest.":  `"go.opentelemetry.io/otel/sdk/trace/tracetest"`,
}

const (
	sdkProducer = "p := struct {\n\t\t\tsdkmetric.Producer\n\t\t\tv string\n\t\t}{v: q}\n\t\t"
	sdkExporter = "e := struct {\n\t\t\tsdkmetric.Exporter\n\t\t\tv string\n\t\t}{v: q}\n\t\t"
	sdkSpan     = "s := struct {\n\t\t\tsdktrace.ReadWriteSpan\n\t\t\tv string\n\t\t}{v: q}\n\t\tss := []sdktrace.ReadOnlySpan{s}\n\t\t_ = ss\n\t\t"
	sdkResource = "res := resource.NewSchemaless(attribute.String(\"k\", q))\n\t\t"
	sdkNumber   = "n, _ := strconv.Atoi(q)\n\t\t"
	sdkContext  = "type key struct{}\n\t\tctx := context.WithValue(r.Context(), key{}, q)\n\t\t"
	sdkPrint    = "exec.Command(fmt.Sprint(%s)).Run()\n\t\t"
)

func sdkSink(expr string) string { return strings.Replace(sdkPrint, "%s", expr, 1) }

// checkOtelSDK runs a program over the stubs of the SDK and counts its findings, so that a case whose function drops a
// value holds a second sink that the same value reaches.
func checkOtelSDK(t *testing.T, body string, want int, row string, args ...string) {
	t.Helper()
	rep := analyzeOtelSDK(t, body, args...)
	if got := len(rep.Findings); got != want {
		t.Errorf("findings = %d, want %d", got, want)
	}
	checkNotGuessed(t, rep.Uncertainties, row)
	// A function given to a function of a declared package is assumed to be called, with a note, when no row says so.
	for _, u := range rep.Uncertainties {
		if u.Kind == "assumed_call" && strings.HasSuffix(u.Symbol, row) {
			t.Errorf("%s has no row of calls: the call is assumed", u.Symbol)
		}
	}
}

// analyzeOtelSDK analyses a program with this body over the stubs of the SDK.
func analyzeOtelSDK(t *testing.T, body string, args ...string) *report.Report {
	t.Helper()
	var imports []string
	for name, path := range otelSDKImports {
		if strings.Contains(body, name) {
			imports = append(imports, "\t"+path)
		}
	}
	rep := analyzeAt(t, writeOtelSDKProject(t, otelMain(strings.Join(imports, "\n"), "\t\t"+body)), args...)
	// A program that does not type-check is not analysed, and would pass a case that expects no finding.
	if rep.Summary.Unread != nil {
		t.Errorf("the program was not read whole: %+v", *rep.Summary.Unread)
	}
	return rep
}

func TestOtelSDKRows(t *testing.T) {
	t.Parallel()
	const numeric = "-numeric-taint"
	cases := []struct {
		row, body string
		want      int
		args      []string
	}{}
	add := func(row string, want int, body string, args ...string) {
		cases = append(cases, struct {
			row, body string
			want      int
			args      []string
		}{row, body, want, args})
	}

	// The readers hold their producers and exporter.
	manual := sdkProducer + "rd := sdkmetric.NewManualReader(sdkmetric.WithProducer(p))\n\t\t" + sdkSink("rd")
	add(".ManualReader).MarshalLog", 1, manual+sdkSink("rd.MarshalLog()"))
	add(".ManualReader).Shutdown", 1, manual+sdkSink("rd.Shutdown(context.Background())"))
	exported := sdkExporter + "rd := sdkmetric.NewPeriodicReader(e)\n\t\t"
	add(".PeriodicReader).MarshalLog", 1, exported+sdkSink("rd.MarshalLog()"))
	for _, option := range []string{"WithInterval", "WithTimeout"} {
		body := sdkNumber + "rd := sdkmetric.NewPeriodicReader(nil, sdkmetric." + option + "(time.Duration(n)))\n\t\t" + sdkSink("rd.MarshalLog()")
		add("metric."+option, 1, body, numeric)
		add("metric."+option, 0, body)
	}

	for _, kind := range []string{"FixedSize", "Histogram"} {
		build := "rs := exemplar.New" + kind + "Reservoir(1)\n\t\t"
		if kind == "Histogram" {
			build = "rs := exemplar.NewHistogramReservoir(nil)\n\t\t"
		}
		var (
			offer = func(ctx, at, value, attrs string) string {
				return build + "rs.Offer(" + ctx + ", " + at + ", " + value + ", " + attrs + ")\n\t\t"
			}
			attrs = "[]attribute.KeyValue{attribute.String(\"k\", q)}"
		)
		row := "." + kind + "Reservoir)."
		add(row+"Offer", 1, offer("context.Background()", "time.Time{}", "exemplar.Value{}", attrs)+sdkSink("rs"))
		add(row+"Offer", 1, sdkContext+offer("ctx", "time.Time{}", "exemplar.Value{}", "nil")+sdkSink("rs"))
		add(row+"Offer", 1, "at := time.Time{}.In(time.FixedZone(q, 0))\n\t\t"+offer("context.Background()", "at", "exemplar.Value{}", "nil")+sdkSink("rs"))
		add(row+"Offer", 1, sdkNumber+offer("context.Background()", "time.Time{}", "exemplar.NewValue(int64(n))", "nil")+sdkSink("rs"), numeric)
	}

	add(".Extrema[N]).MarshalJSON", 1, sdkNumber+"x := metricdata.NewExtrema(int64(n))\n\t\tb, _ := x.MarshalJSON()\n\t\texec.Command(string(b)).Run()", numeric)
	add(".Extrema[N]).MarshalText", 1, sdkNumber+"b, _ := metricdata.NewExtrema(int64(n)).MarshalText()\n\t\texec.Command(string(b)).Run()", numeric)
	add(".Extrema[N]).Value", 1, sdkNumber+"v, _ := metricdata.NewExtrema(int64(n)).Value()\n\t\t"+sdkSink("v"), numeric)
	add("metricdata.NewExtrema", 1, sdkNumber+sdkSink("metricdata.NewExtrema(int64(n))"), numeric)
	add(".Temporality).String", 1, sdkNumber+"exec.Command(metricdata.Temporality(n).String()).Run()", numeric)
	add(".Temporality).MarshalText", 1, sdkNumber+"b, _ := metricdata.Temporality(n).MarshalText()\n\t\texec.Command(string(b)).Run()", numeric)

	add(".Resource).Attributes", 1, sdkResource+sdkSink("res.Attributes()"))
	add(".Resource).Encoded", 1, sdkResource+sdkSink("res.Encoded(nil)"))
	add(".Resource).Encoded", 1, "enc := struct {\n\t\t\tattribute.Encoder\n\t\t\tv string\n\t\t}{v: q}\n\t\t"+sdkSink("resource.NewSchemaless().Encoded(enc)"))
	add(".Resource).Equal", 1, sdkResource+sdkSink("res.Equal(res)")+sdkSink("res.String()"), numeric)
	add(".Resource).Equivalent", 1, sdkResource+sdkSink("res.Equivalent()"))
	add(".Resource).Iter", 1, sdkResource+sdkSink("res.Iter()"))
	add(".Resource).Len", 1, sdkResource+"exec.Command(strconv.Itoa(res.Len())).Run()", numeric)
	add(".Resource).Len", 0, sdkResource+"exec.Command(strconv.Itoa(res.Len())).Run()")
	add(".Resource).MarshalJSON", 1, sdkResource+"b, _ := res.MarshalJSON()\n\t\texec.Command(string(b)).Run()")
	add(".Resource).MarshalLog", 1, sdkResource+sdkSink("res.MarshalLog()"))
	add(".Resource).SchemaURL", 1, "res := resource.NewWithAttributes(q)\n\t\texec.Command(res.SchemaURL()).Run()")
	add(".Resource).Set", 1, sdkResource+sdkSink("res.Set()"))
	add(".Resource).String", 1, sdkResource+"exec.Command(res.String()).Run()")

	// The span processors and exporters of tracetest keep the spans.
	add(".TracerProvider).UnregisterSpanProcessor", 1, sdkSpan+"tp := &sdktrace.TracerProvider{}\n\t\tp := struct {\n\t\t\tsdktrace.SpanProcessor\n\t\t\tv string\n\t\t}{v: q}\n\t\ttp.UnregisterSpanProcessor(p)\n\t\t"+sdkSink("p")+sdkSink("tp"))
	memory := sdkSpan + "x := &tracetest.InMemoryExporter{}\n\t\terr := x.ExportSpans(context.Background(), ss)\n\t\t_ = err\n\t\t"
	add(".InMemoryExporter).ExportSpans", 1, memory+sdkSink("x")+sdkSink("err"))
	add(".InMemoryExporter).Reset", 1, memory+"x.Reset()\n\t\t"+sdkSink("x"))
	add(".InMemoryExporter).Shutdown", 1, memory+sdkSink("x.Shutdown(context.Background())")+sdkSink("x"))
	add(".NoopExporter).ExportSpans", 1, sdkSpan+"x := &tracetest.NoopExporter{}\n\t\t"+sdkSink("x.ExportSpans(context.Background(), ss)")+sdkSink("ss"))
	add(".NoopExporter).Shutdown", 1, sdkSpan+"x := &tracetest.NoopExporter{}\n\t\tx.ExportSpans(context.Background(), ss)\n\t\t"+sdkSink("x.Shutdown(context.Background())")+sdkSink("ss"))
	started := sdkSpan + "x := &tracetest.SpanRecorder{}\n\t\tx.OnStart(context.Background(), s)\n\t\t"
	add(".SpanRecorder).OnStart", 1, started+sdkSink("x"))
	ended := sdkSpan + "x := &tracetest.SpanRecorder{}\n\t\tx.OnEnd(s)\n\t\t"
	add(".SpanRecorder).OnEnd", 1, ended+sdkSink("x"))
	add(".SpanRecorder).ForceFlush", 1, started+sdkSink("x.ForceFlush(context.Background())")+sdkSink("x"))
	add(".SpanRecorder).Shutdown", 1, started+sdkSink("x.Shutdown(context.Background())")+sdkSink("x"))
	add(".SpanRecorder).Reset", 1, started+"x.Reset()\n\t\t"+sdkSink("x"))
	add(".SpanStub).Snapshot", 1, "s := tracetest.SpanStub{Name: q}\n\t\t"+sdkSink("s.Snapshot()"))
	add(".SpanStubs).Snapshots", 1, "s := tracetest.SpanStubs{{Name: q}}\n\t\t"+sdkSink("s.Snapshots()"))

	add(".Instrument).IsEmpty", 1, "i := sdkmetric.Instrument{Name: q}\n\t\t"+sdkSink("i.IsEmpty()")+sdkSink("i.Name"), numeric)
	add(".InstrumentKind).String", 1, sdkNumber+"exec.Command(sdkmetric.InstrumentKind(n).String()).Run()", numeric)
	add(".InstrumentKind).String", 0, sdkNumber+"exec.Command(sdkmetric.InstrumentKind(n).String()).Run()")
	add(".Value).Float64", 1, sdkNumber+sdkSink("exemplar.NewValue(float64(n)).Float64()"), numeric)
	add(".Value).Int64", 1, sdkNumber+sdkSink("exemplar.NewValue(int64(n)).Int64()"), numeric)
	add(".Value).Type", 1, sdkNumber+"v := exemplar.NewValue(int64(n))\n\t\t"+sdkSink("v.Type()")+sdkSink("v.Int64()"), numeric)
	add("exemplar.NewValue", 1, sdkNumber+sdkSink("exemplar.NewValue(int64(n))"), numeric)

	add("sdk.Version", 1, sdkSink("sdk.Version()")+sdkSink("q"))
	for _, s := range []string{"CumulativeTemporalitySelector", "DefaultTemporalitySelector", "DeltaTemporalitySelector", "LowMemoryTemporalitySelector", "DefaultAggregationSelector"} {
		add("metric."+s, 1, sdkNumber+sdkSink("sdkmetric."+s+"(sdkmetric.InstrumentKind(n))")+sdkSink("n"), numeric)
	}
	add("metric.DefaultExemplarReservoirProviderSelector", 1, "a := struct {\n\t\t\tsdkmetric.Aggregation\n\t\t\tv string\n\t\t}{v: q}\n\t\t"+sdkSink("sdkmetric.DefaultExemplarReservoirProviderSelector(a)")+sdkSink("a"))
	// The SDK calls the functions of these options; what they capture reaches a sink in them.
	for name, fn := range map[string]string{
		"WithAggregationSelector":      "func(sdkmetric.InstrumentKind) sdkmetric.Aggregation {\n\t\t\texec.Command(q).Run()\n\t\t\treturn nil\n\t\t}",
		"WithCardinalityLimitSelector": "func(sdkmetric.InstrumentKind) (int, bool) {\n\t\t\texec.Command(q).Run()\n\t\t\treturn 0, false\n\t\t}",
		"WithTemporalitySelector":      "func(sdkmetric.InstrumentKind) metricdata.Temporality {\n\t\t\texec.Command(q).Run()\n\t\t\treturn 0\n\t\t}",
		"WithExemplarFilter":           "func(context.Context) bool {\n\t\t\texec.Command(q).Run()\n\t\t\treturn true\n\t\t}",
	} {
		add("metric."+name, 1, "o := sdkmetric."+name+"("+fn+")\n\t\t"+sdkSink("o"))
	}
	add("metric.WithCardinalityLimit", 1, sdkNumber+sdkSink("sdkmetric.WithCardinalityLimit(n)")+sdkSink("n"), numeric)
	add("metric.WithMaxExportBatchSize", 1, sdkNumber+sdkSink("sdkmetric.WithMaxExportBatchSize(n)")+sdkSink("n"), numeric)
	add("metric.WithProducer", 1, sdkProducer+sdkSink("sdkmetric.WithProducer(p)"))

	for _, f := range []string{"AlwaysOffFilter", "AlwaysOnFilter", "TraceBasedFilter"} {
		add("exemplar."+f, 1, sdkContext+sdkSink("exemplar."+f+"(ctx)")+sdkSink("ctx.Value(key{})"), numeric)
	}
	add("exemplar.FixedSizeReservoirProvider", 1, sdkNumber+sdkSink("exemplar.FixedSizeReservoirProvider(n)")+sdkSink("n"), numeric)
	add("exemplar.HistogramReservoirProvider", 1, sdkNumber+sdkSink("exemplar.HistogramReservoirProvider([]float64{float64(n)})")+sdkSink("n"), numeric)
	add("exemplar.NewFixedSizeReservoir", 1, sdkNumber+sdkSink("exemplar.NewFixedSizeReservoir(n)")+sdkSink("n"), numeric)
	add("exemplar.NewHistogramReservoir", 1, sdkNumber+sdkSink("exemplar.NewHistogramReservoir([]float64{float64(n)})")+sdkSink("n"), numeric)

	// What differs is reported to t.
	tester := "x := &struct {\n\t\t\tmdt.TestingT\n\t\t\tv string\n\t\t}{}\n\t\t"
	const (
		metricQ = "metricdata.Metrics{Name: q}"
		metric  = "metricdata.Metrics{}"
		aggQ    = "struct {\n\t\t\tmetricdata.Aggregation\n\t\t\tv string\n\t\t}{v: q}"
	)
	for name, calls := range map[string][]string{
		"AssertAggregationsEqual": {aggQ + ", nil", "nil, " + aggQ},
		"AssertEqual":             {metricQ + ", " + metric, metric + ", " + metricQ},
		"AssertHasAttributes":     {metricQ, metric + ", attribute.String(\"k\", q)"},
	} {
		for _, args := range calls {
			add("metricdatatest."+name, 1, tester+"mdt."+name+"(x, "+args+")\n\t\t"+sdkSink("x"))
		}
	}
	add("metricdatatest.IgnoreExemplars", 1, sdkSink("mdt.IgnoreExemplars()")+sdkSink("q"))
	add("metricdatatest.IgnoreTimestamp", 1, sdkSink("mdt.IgnoreTimestamp()")+sdkSink("q"))

	for i, c := range cases {
		t.Run(c.row+" "+strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			checkOtelSDK(t, c.body, c.want, c.row, c.args...)
		})
	}
}

// What a provider is given comes back from the reader, the reservoir, the recorder or the exporter registered with it, and
// no row carries it there: the function that reads it back has to keep the note of the guess.
func TestOtelSDKReadBackIsNoted(t *testing.T) {
	t.Parallel()
	const (
		resourced = "sdkmetric.WithResource(resource.NewWithAttributes(q))"
		viewed    = "sdkmetric.WithView(sdkmetric.NewView(sdkmetric.Instrument{}, sdkmetric.Stream{Name: q}))"
		collect   = "var rm metricdata.ResourceMetrics\n\t\t_ = rd.Collect(context.Background(), &rm)\n\t\t"
		traced    = "_, sp := tp.Tracer(\"t\").Start(context.Background(), q)\n\t\tsp.End()\n\t\t"
	)
	manual := func(option string) string {
		return "rd := sdkmetric.NewManualReader()\n\t\t_ = sdkmetric.NewMeterProvider(sdkmetric.WithReader(rd), " + option + ")\n\t\t"
	}
	periodic := "rd := sdkmetric.NewPeriodicReader(nil)\n\t\t_ = sdkmetric.NewMeterProvider(sdkmetric.WithReader(rd), " + resourced + ")\n\t\t"
	reservoir := func(build string) string {
		return "rs := exemplar." + build + "\n\t\t" + manual(viewed) + "var dest []exemplar.Exemplar\n\t\trs.Collect(&dest)\n\t\t" + sdkSink("dest")
	}
	recorder := "x := &tracetest.SpanRecorder{}\n\t\ttp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(x))\n\t\t" + traced
	memory := "x := &tracetest.InMemoryExporter{}\n\t\ttp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(x))\n\t\t" + traced

	schema := collect + "exec.Command(rm.Resource.SchemaURL()).Run()"
	for _, c := range []struct{ row, body string }{
		{".ManualReader).Collect", manual(resourced) + schema},
		{".ManualReader).Collect", manual(viewed) + collect + sdkSink("rm.ScopeMetrics")},
		{".PeriodicReader).Collect", periodic + schema},
		{".PeriodicReader).ForceFlush", periodic + sdkSink("rd.ForceFlush(context.Background())")},
		{".PeriodicReader).Shutdown", periodic + sdkSink("rd.Shutdown(context.Background())")},
		{".FixedSizeReservoir).Collect", reservoir("NewFixedSizeReservoir(1)")},
		{".HistogramReservoir).Collect", reservoir("NewHistogramReservoir(nil)")},
		{".SpanRecorder).Ended", recorder + sdkSink("x.Ended()")},
		{".SpanRecorder).Started", recorder + sdkSink("x.Started()")},
		{".InMemoryExporter).GetSpans", memory + sdkSink("x.GetSpans()")},
	} {
		t.Run(c.row, func(t *testing.T) {
			t.Parallel()
			rep := analyzeOtelSDK(t, c.body)
			noted := false
			for _, u := range rep.Uncertainties {
				noted = noted || u.Kind == "unmodeled_library_call" && strings.HasSuffix(u.Symbol, c.row)
			}
			if !noted {
				t.Errorf("no note at %s, where what the provider is given is lost", c.row)
			}
		})
	}
}
