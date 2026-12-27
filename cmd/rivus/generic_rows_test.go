package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const genericRowsApp = `package main

func sink(s string)      {}
func clean(s string) string { return s }
func pass(s string) string  { return "" }
func held(s string) string  { return s }

type Msg struct{ S string }
type Other struct{ S string }

type Stream[T any] interface {
	Recv() (*T, error)
	Send(*T) error
	Wrap(s string) string
}

// Stream2 has a name that starts as Stream does: no row of Stream is for it.
type Stream2[T any] interface{ Recv() (*T, error) }

type Alias = Stream[Msg]

type Req[T any] struct{ V T }

func (r *Req[T]) Value() string { return "" }
func (r *Req[T]) Leak() string  { return source() }

func first(st Stream[Msg])   { m, _ := st.Recv(); sink(m.S) }
func second(st Stream[Other]) { m, _ := st.Recv(); sink(m.S) }
func aliased(st Alias)        { m, _ := st.Recv(); sink(m.S) }
func generic[T any](st Stream[T], f func(*T) string) {
	m, _ := st.Recv()
	sink(f(m))
}
func held1(st Stream[Msg]) { recv := st.Recv; m, _ := recv(); sink(m.S) }
func control(st Stream2[Msg]) { m, _ := st.Recv(); sink(m.S) }

func method(r *Req[Msg])   { sink(r.Value()) }
func paramType(r *Req[Msg]) { sink(r.V.S) }
func leak(r *Req[Msg])       { sink(r.Leak()) }
func sliceParam(r []*Req[Msg]) { sink(r[0].V.S) }

func sent(st Stream[Msg]) { m := &Msg{S: source()}; st.Send(m) }
func wrapped(st Stream[Msg]) { sink(st.Wrap(source())) }

func source() string { return "" }

type impl struct{}

func (impl) Handle(s string) { sink(s) }

type Handler[T any] interface{ Handle(T) }

func main() {
	var h Handler[string] = impl{}
	h.Handle("")
	generic[Msg](nil, func(m *Msg) string { return m.S })
}
`

// genericFindings are the findings of the run, as the report writes them.
func genericFindings(t *testing.T, app, rules string) []string {
	t.Helper()
	got := brAnalyze(t, app, "-rules", brRules(t, app, "r.yaml", rules))
	var r struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(got.raw, &r); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range r.Findings {
		out = append(out, string(f))
	}
	return out
}

// A row of a method of a generic interface or type written without type arguments is for every instance that the program
// has, and one written with them for that instance.
func TestRowWithoutTypeArgumentsMeetsEveryInstance(t *testing.T) {
	t.Parallel()
	app := t.TempDir()
	write(t, filepath.Join(app, "go.mod"), "module app\n\ngo 1.24\n")
	write(t, filepath.Join(app, "main.go"), genericRowsApp)
	const sinkRow = "sinks:\n  - {symbol: app.sink, args: [0], category: command_injection}\n"
	for _, c := range []struct {
		name, rules string
		want, not   []string
	}{
		{"bare call_result", "sources:\n  - {symbol: (app.Stream).Recv, kind: call_result, labels: [user_input]}\n" + sinkRow,
			[]string{"app.first", "app.second", "app.aliased", "app.generic", "app.held1"}, []string{"app.control"}},
		{"written instance", "sources:\n  - {symbol: \"(app.Stream[app.Msg]).Recv\", kind: call_result, labels: [user_input]}\n" + sinkRow,
			[]string{"app.first", "app.aliased"}, []string{"app.second", "app.control"}},
		{"method of a generic type", "sources:\n  - {symbol: (*app.Req).Value, kind: call_result, labels: [user_input]}\n" + sinkRow,
			[]string{"app.method"}, []string{"app.paramType"}},
		{"param_type", "sources:\n  - {kind: param_type, type: \"*app.Req\", labels: [user_input]}\n" + sinkRow,
			[]string{"app.paramType"}, []string{"app.sliceParam"}},
		{"sink", "sources:\n  - {symbol: app.source, kind: call_result, labels: [user_input]}\nsinks:\n  - {symbol: (app.Stream).Send, args: [0], category: command_injection}\n",
			[]string{"app.sent"}, nil},
		{"sanitizer", "sources:\n  - {symbol: app.source, kind: call_result, labels: [user_input]}\n" + sinkRow + "sanitizers:\n  - {symbol: (app.Stream).Wrap, drops: [\"*\"]}\n",
			nil, []string{"app.wrapped"}},
		{"propagator", "sources:\n  - {symbol: app.source, kind: call_result, labels: [user_input]}\n" + sinkRow + "propagators:\n  - {symbol: (app.Stream).Wrap, flows: [{from: arg0, to: result}]}\n",
			[]string{"app.wrapped"}, nil},
		{"body kept", "sources:\n  - {symbol: app.source, kind: call_result, labels: [user_input]}\n" + sinkRow,
			[]string{"app.leak"}, nil},
		{"body replaced", "replaces_bodies: true\nsources:\n  - {symbol: app.source, kind: call_result, labels: [user_input]}\n" + sinkRow + "propagators:\n  - {symbol: (*app.Req).Leak, pure: true}\n",
			nil, []string{"app.leak"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := genericFindings(t, app, "ruleset: t@1\n"+c.rules)
			has := func(fn string) bool {
				return slices.ContainsFunc(got, func(id string) bool { return strings.Contains(id, fn) })
			}
			for _, fn := range c.want {
				if !has(fn) {
					t.Errorf("no finding in %s: %v", fn, got)
				}
			}
			for _, fn := range c.not {
				if has(fn) {
					t.Errorf("a finding in %s: %v", fn, got)
				}
			}
		})
	}
	t.Run("implementations", func(t *testing.T) {
		got := genericFindings(t, app, `model: test/generic_implementations
language: go
entries:
  - function: (app.Handler).Handle
    match: implementations
    value_from: [{label: http.request, at: arg0, as: parameter}]
  - function: app.sink
    used_as: [{label: process.program, at: arg0}]
`)
		if !slices.ContainsFunc(got, func(id string) bool { return strings.Contains(id, "(app.impl).Handle") }) {
			t.Errorf("no finding in (app.impl).Handle: %v", got)
		}
	})
}

// A project with a second language is read as one merged program: the rows without type arguments meet the instances of
// the Go part there too. The extractor of the second language is named by a command that is not there, so it is skipped.
func TestRowWithoutTypeArgumentsInAProjectOfTwoLanguages(t *testing.T) {
	t.Parallel()
	app := t.TempDir()
	write(t, filepath.Join(app, "go.mod"), "module app\n\ngo 1.24\n")
	write(t, filepath.Join(app, "main.go"), genericRowsApp)
	write(t, filepath.Join(app, "pubspec.yaml"), "name: app\n")
	rules := modelAndRules(t, `model: test/generic_rows
language: go
entries:
- function: (app.Stream).Recv
  value_from: [{at: result, label: http.request}]
- function: app.sink
  used_as: [{at: arg0, label: process.arguments}]
`, `rules:
- extend: command_injection
  add: {pairs: [{pair: test_file_content/generic_rows, used_as: [{at: arg0, function: app.sink}], value_from: [{label: file.content}]}]}
`)
	out := runIn(t, binary, app, []string{"RIVUS_DART_EXTRACTOR=rivus-no-such-extractor"}, append([]string{"analyze"}, rules...)...)
	var r struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(r.Findings, func(f json.RawMessage) bool { return strings.Contains(string(f), "app.first") }) {
		t.Errorf("no finding in app.first: %s", out)
	}
}
