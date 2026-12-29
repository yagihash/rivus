package main

import "testing"

// writeOtelRecordProject is a program that vendors stubs of the log record of OpenTelemetry Go, of the API and of the SDK.
// The bodies of the stubs drop every value and call no function, so a finding comes from the rows of the pack.
func writeOtelRecordProject(t *testing.T, main string) string {
	t.Helper()
	root := t.TempDir()
	const (
		otel   = "go.opentelemetry.io/otel"
		api    = otel + "/log"
		sdklog = otel + "/sdk/log"
	)
	record := func(severity string) string {
		return `
type Record struct{}

func (r *Record) SetTimestamp(t time.Time)         {}
func (r *Record) Timestamp() time.Time             { return time.Time{} }
func (r *Record) SetObservedTimestamp(t time.Time) {}
func (r *Record) ObservedTimestamp() time.Time     { return time.Time{} }
func (r *Record) SetSeverity(s ` + severity + `)         {}
func (r *Record) Severity() ` + severity + `             { return 0 }
func (r *Record) AttributesLen() int               { return 0 }
`
	}
	writeTree(t, root, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.21\n\nrequire (\n\t" + api + " v1.48.0\n\t" + sdklog + " v1.48.0\n)\n",
		"vendor/modules.txt": "# " + api + " v1.48.0\n## explicit; go 1.21\n" + api + "\n" +
			"# " + sdklog + " v1.48.0\n## explicit; go 1.21\n" + sdklog + "\n",
		"vendor/" + api + "/log.go": `package log

import "time"

type KeyValue struct{}

func String(k, v string) KeyValue { return KeyValue{} }

func (r *Record) AddAttributes(kvs ...KeyValue) {}

type Severity int

func (s Severity) String() string { return "" }
` + record("Severity"),
		"vendor/" + sdklog + "/log.go": `package log

import (
	"time"

	"go.opentelemetry.io/otel/log"
)
` + record("log.Severity") + `
func (r *Record) AddAttributes(kvs ...log.KeyValue) {}
func (r *Record) DroppedAttributes() int { return 0 }
`,
		"main.go": main,
	})
	return root
}

// A time and a severity that a log record is given can be read back from it. A severity and a count are numbers, followed
// with -numeric-taint only.
func TestOtelLogRecordRows(t *testing.T) {
	t.Parallel()
	const (
		api = `"encoding/json"
	"fmt"
	"strconv"
	"time"
	"go.opentelemetry.io/otel/log"`
		sdk = `"encoding/json"
	"fmt"
	"strconv"
	"time"
	"go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"`
		// The variables make every case use every import, and give it a time and a number from outside.
		input = `var at time.Time
		json.Unmarshal([]byte(q), &at)
		n, _ := strconv.Atoi(q)
		_, _, _ = at, n, fmt.Sprint
		`
	)
	type recordCase struct {
		name, body string
		numeric    bool
		want       bool
	}
	var wants []bool
	var programs []packCase
	for _, rec := range []struct{ name, imports, decl string }{
		{"api", api, "var rec log.Record\n\t\t"},
		{"sdk", sdk, "var rec sdklog.Record\n\t\t_ = log.Severity(0)\n\t\t"},
	} {
		cases := []recordCase{
			{"the time", `rec.SetTimestamp(at)
		exec.Command(fmt.Sprint(rec.Timestamp())).Run()`, false, true},
			{"the observed time", `rec.SetObservedTimestamp(at)
		exec.Command(fmt.Sprint(rec.ObservedTimestamp())).Run()`, false, true},
			{"a time that was not given", `exec.Command(fmt.Sprint(rec.Timestamp())).Run()`, false, false},
			{"the severity", `rec.SetSeverity(log.Severity(n))
		exec.Command(fmt.Sprint(int(rec.Severity()))).Run()`, true, true},
			{"the name of the severity", `rec.SetSeverity(log.Severity(n))
		exec.Command(rec.Severity().String()).Run()`, true, true},
			{"the name of a severity that was not given", `rec.SetSeverity(log.Severity(1))
		exec.Command(rec.Severity().String()).Run()`, true, false},
			{"the number of attributes", `rec.AddAttributes(log.String("k", q))
		exec.Command(fmt.Sprint(rec.AttributesLen())).Run()`, true, true},
			{"the number of attributes without numeric taint", `rec.AddAttributes(log.String("k", q))
		exec.Command(fmt.Sprint(rec.AttributesLen())).Run()`, false, false},
			{"the number of attributes of an empty record", `exec.Command(fmt.Sprint(rec.AttributesLen())).Run()`, true, false},
		}
		if rec.name == "sdk" {
			const dropped = `rec.AddAttributes(log.String("k", q))
		exec.Command(fmt.Sprint(rec.DroppedAttributes())).Run()`
			for _, numeric := range []bool{true, false} {
				name := "the number of dropped attributes"
				if !numeric {
					name += " without numeric taint"
				}
				cases = append(cases, recordCase{name, dropped, numeric, numeric})
			}
		}
		for _, c := range cases {
			// The control is a flow that needs no row, so that a case that finds nothing else is known to be analysed.
			control := "\n\t\texec.Command(q).Run()"
			p := packCase{name: rec.name + ": " + c.name, imports: rec.imports, body: "		" + input + rec.decl + c.body + control}
			if c.numeric {
				p.flags = []string{"-numeric-taint"}
			}
			programs = append(programs, p)
			wants = append(wants, c.want)
		}
	}
	results := analyzeCasesByFlags(t, writeOtelRecordProject, programs)
	for i, p := range programs {
		t.Run(p.name, func(t *testing.T) {
			want := 1
			if wants[i] {
				want = 2
			}
			if got := len(results[i].findings); got != want {
				t.Errorf("findings = %d, want %d: %v", got, want, results[i].rep.Uncertainties)
			}
		})
	}
}
