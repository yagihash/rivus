package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const fieldWriteModel = `model: t/fieldwrite
language: go
labels:
  used_as: [{name: t/url.host, means: the host a request goes to}]
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- field: net/http.Request.URL.Host
  used_as: [{label: t/url.host, at: value}]
  rationale: the request goes to the host of its URL
`

const fieldWriteRules = `rules:
- rule: host
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: t/url.host}]}]
`

type fieldWriteRun struct {
	Findings []struct {
		Sink struct {
			Func, Symbol string
			Position     struct{ Line int }
		} `json:"sink"`
	} `json:"findings"`
	Uncertainties []struct{ Kind, Detail string } `json:"uncertainties"`
}

// fieldWriteAnalyze gives the functions that have a finding, and the line of the sink of each.
func fieldWriteAnalyze(t *testing.T, source, model string) (fieldWriteRun, map[string]int) {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), source)
	out := runIn(t, binary, dir, nil, append([]string{"analyze"}, append(modelAndRules(t, model, fieldWriteRules), "./...")...)...)
	var r fieldWriteRun
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	found := map[string]int{}
	for _, f := range r.Findings {
		found[f.Sink.Func[strings.LastIndexByte(f.Sink.Func, '.')+1:]] = f.Sink.Position.Line
	}
	return r, found
}

// The line of the first line of source that has the text, from 1.
func markLine(source, text string) int {
	return strings.Count(source[:strings.Index(source, text)], "\n") + 1
}

func TestAssignmentToAFieldIsASink(t *testing.T) {
	t.Parallel()
	const source = `package main

import (
	"net/http"
	"net/url"
)

func Get() string { return "" }

func direct(q *http.Request)   { q.URL.Host = Get() } // direct
func variable(q *http.Request) { u := q.URL; u.Host = Get() } // variable
func assign(q *http.Request) { // assign
	u := &url.URL{}
	u.Host = Get()
	q.URL = u // assigned
}
func literal() *http.Request {
	u := &url.URL{}
	u.Host = Get()
	return &http.Request{URL: u} // literal
}
func captured(q *http.Request) {
	u := q.URL
	func() { _ = u }()
	u.Host = Get() // captured
}
func set(q *http.Request, h string)        { q.URL.Host = h } // helper
func through(q *http.Request)              { set(q, Get()) }
func setURL(q *http.Request, u *url.URL)   { q.URL = u } // helperURL
func throughURL(q *http.Request) {
	u := &url.URL{}
	u.Host = Get()
	setURL(q, u)
}

func header(q *http.Request)   { q.Header = http.Header{"X": {Get()}} }
func rawQuery(q *http.Request) { q.URL.RawQuery = Get() }
func safe(q *http.Request)     { q.URL.Host = "example.com" }
func alone() *url.URL {
	u := &url.URL{}
	u.Host = Get()
	return u
}
func copied(q *http.Request) string {
	u := *q.URL
	u.Host = Get()
	return u.String()
}
func query(q *http.Request) { q.URL = &url.URL{RawQuery: Get()} }

func main() {}
`
	_, found := fieldWriteAnalyze(t, source, fieldWriteModel)
	want := map[string]int{
		"direct":   markLine(source, "// direct"),
		"variable": markLine(source, "// variable"),
		"assign":   markLine(source, "// assigned"),
		"literal":  markLine(source, "// literal"),
		"captured": markLine(source, "// captured"),
		"set":      markLine(source, "// helper\n"),
		"setURL":   markLine(source, "// helperURL"),
	}
	for name, line := range want {
		if found[name] != line {
			t.Errorf("%s: the finding is at line %d, want %d", name, found[name], line)
		}
		delete(found, name)
	}
	if len(found) > 0 {
		t.Errorf("findings that are none: %v", found)
	}
}

// Where no line of the program says `Host`, what is assigned is still told apart from its Host; an assigned value that
// is tainted as a whole is reported.
func TestAssignmentToAFieldWhoseNameTheProgramNeverUses(t *testing.T) {
	t.Parallel()
	const source = `package main

import (
	"net/http"
	"net/url"
)

func Get() string { return "" }

func query(q *http.Request)    { q.URL = &url.URL{RawQuery: Get()} }
func rawQuery(q *http.Request) { q.URL.RawQuery = Get() }
func header(q *http.Request)   { q.Header = http.Header{"X": {Get()}} }
func parsed(q *http.Request) {
	u, _ := url.Parse(Get())
	q.URL = u
}

func main() {}
`
	r, found := fieldWriteAnalyze(t, source, fieldWriteModel)
	if _, ok := found["parsed"]; !ok || len(found) != 1 {
		t.Errorf("findings in %v, want parsed alone; uncertainties %+v", found, r.Uncertainties)
	}
}

// A name that the declared type does not have is said, and the assigned value is read whole.
func TestAssignmentToAFieldWithAMisspelledName(t *testing.T) {
	t.Parallel()
	const source = `package main

type URL struct{ Host, RawQuery string }
type Request struct{ URL *URL }

func Get() string { return "" }

func query(q *Request) { q.URL = &URL{RawQuery: Get()} }

func main() {}
`
	r, found := fieldWriteAnalyze(t, source, strings.Replace(fieldWriteModel, "net/http.Request.URL.Host", "zz.Request.URL.Hots", 1))
	if _, ok := found["query"]; !ok || !slices.ContainsFunc(r.Uncertainties, func(u struct{ Kind, Detail string }) bool {
		return u.Kind == "field_unresolved" && strings.Contains(u.Detail, "declares no field Hots")
	}) {
		t.Errorf("findings in %v, uncertainties %+v", found, r.Uncertainties)
	}
}

// A row whose path is no field of the program, or has a name that a listed type does not declare, is said to have met
// nothing; one that is met is not.
func TestAssignmentSinkThatMeetsNothing(t *testing.T) {
	t.Parallel()
	const source = `package main

type URL struct{ Host, RawQuery string }
type Request struct{ URL *URL }
type Any struct{ V any }
type Outer struct{ URL }

func Get() string { return "" }

func below(q *Request) { q.URL.Host = Get() }
func untold(a *Any)    { a.V = Get() }
func embedded(o *Outer) { o.Host = Get() }

func main() {}
`
	rows := func(paths ...string) string {
		m := strings.Replace(fieldWriteModel, "net/http.Request.URL.Host", paths[0], 1)
		for _, p := range paths[1:] {
			m += "- field: " + p + "\n  used_as: [{label: t/url.host, at: value}]\n"
		}
		return m
	}
	for name, c := range map[string]struct {
		paths, unmet []string
	}{
		"met":                        {[]string{"zz.Request.URL.Host"}, nil},
		"no field of the program":    {[]string{"zz.Request.Missing.Host"}, []string{"zz.Request.Missing.Host"}},
		"a misspelled last name":     {[]string{"zz.Request.URL.Hots"}, []string{"zz.Request.URL.Hots"}},
		"a misspelled middle name":   {[]string{"zz.Request.ULR.Host"}, []string{"zz.Request.ULR.Host"}},
		"beside a row that is met":   {[]string{"zz.Request.URL.Host", "zz.Request.URL.Hots"}, []string{"zz.Request.URL.Hots"}},
		"a type that does not tell":  {[]string{"zz.Any.V.Host"}, nil},
		"an embedded field":          {[]string{"zz.Outer.URL.Host"}, nil},
		"an embedded field left out": {[]string{"zz.Outer.Host"}, []string{"zz.Outer.Host"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
			write(t, filepath.Join(dir, "main.go"), source)
			out := runIn(t, binary, dir, nil, append([]string{"analyze"}, append(modelAndRules(t, rows(c.paths...), fieldWriteRules), "./...")...)...)
			var r struct {
				Summary struct {
					Unmatched []struct{ Role, Kind, Symbol string } `json:"unmatched_rules"`
				} `json:"summary"`
			}
			if err := json.Unmarshal(out, &r); err != nil {
				t.Fatal(err)
			}
			var sinks []string
			for _, u := range r.Summary.Unmatched {
				if u.Role == "sink" {
					sinks = append(sinks, u.Symbol)
				}
			}
			if !slices.Equal(sinks, c.unmet) {
				t.Errorf("sinks that met nothing: %v, want %v", sinks, c.unmet)
			}
		})
	}
}
