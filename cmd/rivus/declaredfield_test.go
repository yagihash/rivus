package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A field that a row writes as `argN.F` and the type of the argument declares is read by name although no line of the
// program uses the name; one that the declarations do not have is read with the whole value, and the run says so.
func TestSinkAtAFieldThatTheProgramNeverUses(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"net/url"
)

func Get() string { return "" }

type Addr struct{ Host, Path string }
type Base struct{ Addr *Addr }
type Outer struct{ *Base }
type List struct{ L []Addr }
type One struct{ A *Addr }
type Box[T any] struct{ Unused, Note T }

func Use(o *Outer)     {}
func Open(b Box[string]) {}
func To(v any)         {}
func Each(l *List)     {}
func Rest(l *List)     {}
func Index(o *One)     {}
func Tail(o *One)      {}

func header(c *http.Client) {
	q, _ := http.NewRequest("GET", "http://example.com", nil)
	q.Header.Set("X", Get())
	c.Do(q)
}

func host(c *http.Client) {
	q, _ := http.NewRequest("GET", "http://"+Get(), nil)
	c.Do(q)
}

func wholeURL(c *http.Client) {
	u, _ := url.Parse(Get())
	q, _ := http.NewRequest("GET", "http://example.com", nil)
	q.URL = u
	c.Do(q)
}

func embeddedBeside() { Use(&Outer{&Base{&Addr{Path: Get()}}}) }
func embeddedWhole()  { var a *Addr; a = newAddr(); Use(&Outer{&Base{a}}) }
func newAddr() *Addr  { return parse(Get()) }
func parse(string) *Addr

func listBeside()  { Each(&List{L: []Addr{{Path: Get()}}}) }
func listWhole()   { Each(&List{L: newList(Get())}) }
func newList(string) []Addr
func noList()  { Rest(&List{L: []Addr{{Path: Get()}}}) }
func noSlice()     { Index(&One{A: newAddr()}) }
func noTail()      { Tail(&One{A: newAddr()}) }

func generic() { Open(Box[string]{Note: Get()}) }
func boxed()   { To(Addr{Path: Get()}) }

func main() {}
`)
	const model = `model: t/declared
language: go
labels:
  used_as: [{name: t/sink.test, means: a sink of test}]
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- function: zz.parse
  moves: [{from: arg0, to: result}]
- function: (*net/http.Client).Do
  used_as: [{label: t/sink.test, at: arg0.AT}]
- function: zz.Use
  used_as: [{label: t/sink.test, at: arg0.Base.Addr.Host}]
- function: zz.Open
  used_as: [{label: t/sink.test, at: arg0.Unused}]
- function: zz.newList
  moves: [{from: arg0, to: result}]
- function: zz.Each
  used_as: [{label: t/sink.test, at: 'arg0.L[].Host'}]
- function: zz.Rest
  used_as: [{label: t/sink.test, at: 'arg0[].L.Host'}]
- function: zz.Index
  used_as: [{label: t/sink.test, at: 'arg0[].A.Host'}]
- function: zz.Tail
  used_as: [{label: t/sink.test, at: 'arg0.A.Host[]'}]
- function: zz.To
  used_as: [{label: t/sink.test, at: arg0.Host}]
`
	const rules = `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: t/sink.test}]}]
`
	run := func(at string) (fromFieldRun, []string) {
		return fromFieldAnalyze(t, dir, nil, append(modelAndRules(t, strings.Replace(model, "arg0.AT", at, 1), rules), "./...")...)
	}
	unresolved := func(r fromFieldRun, sink, name string) bool {
		return slices.ContainsFunc(r.Uncertainties, func(u struct{ Kind, Detail string }) bool {
			return u.Kind == "field_unresolved" && strings.Contains(u.Detail, sink) && strings.Contains(u.Detail, "("+name+")")
		})
	}
	// Host is never written by the program: the header and the Path below an embedded struct are beside it
	r, found := run("arg0.URL.Host")
	if want := []string{"boxed", "embeddedWhole", "generic", "host", "listWhole", "noList", "noSlice", "noTail", "wholeURL"}; !slices.Equal(found, want) {
		t.Errorf("findings in %q, want %q; %+v", found, want, r.Uncertainties)
	}
	if unresolved(r, "Client).Do", "Host") || unresolved(r, "zz.Use", "Host") {
		t.Errorf("field_unresolved for a declared field: %+v", r.Uncertainties)
	}
	// a generic type and a value held as an interface have no declaration to ask
	if !unresolved(r, "zz.To", "Host") || !unresolved(r, "zz.Open", "Unused") {
		t.Errorf("no field_unresolved of zz.To or zz.Open: %+v", r.Uncertainties)
	}
	// a "[]" takes a container that the type has: where it has none, the path is not declared
	for _, sink := range []string{"zz.Rest", "zz.Index", "zz.Tail"} {
		if !unresolved(r, sink, "Host") {
			t.Errorf("no field_unresolved of %s: %+v", sink, r.Uncertainties)
		}
	}
	if unresolved(r, "zz.Each", "Host") {
		t.Errorf("field_unresolved for a field below a slice: %+v", r.Uncertainties)
	}
	r, found = run("arg0.URL.Hots")
	if !slices.Contains(found, "header") || !unresolved(r, "Client).Do", "Hots") {
		t.Errorf("a name that the type does not declare: findings in %q, %+v", found, r.Uncertainties)
	}
}
