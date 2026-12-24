package main

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// What closures do with the values and places they captured and the analysis does not follow is said by a note: at the
// closure of the project that calls a captured function value which writes, and on the project's call of a function of a
// dependency whose closure writes through a captured pointer, or that gives a value to a closure that does not carry it.
// The functions ending in F have a finding, those in N have none and a note, and those in C (a constant, a closure that
// only reads) have neither.
func TestDroppedCaptureGo(t *testing.T) {
	root := t.TempDir()
	third, app := filepath.Join(root, "third"), filepath.Join(root, "app")
	write(t, filepath.Join(third, "go.mod"), "module example.com/third\n\ngo 1.27\n")
	write(t, filepath.Join(third, "third.go"), `package third

type Cfg struct{ V string }
type P func(*Cfg)

func WithV(s string) P       { return func(c *Cfg) { c.V = s } }
func Into(dst *string) P     { return func(c *Cfg) { *dst = c.V } }
func IntoConst(dst *string) P { return func(c *Cfg) { *dst = "x" } }
func ReadOnly(dst *string) P { return func(c *Cfg) { c.V = *dst } }
func New(opts ...P) *Cfg {
	c := &Cfg{}
	for _, o := range opts {
		o(c)
	}
	return c
}

func Setter(dst *string) func(string) { return func(v string) { *dst = v } }

type hold struct{ fn func(*Cfg) }

func mk(s string) *hold { return &hold{func(c *Cfg) { c.V = s }} }

var mkv = mk

func MadeThroughValue(s string) *Cfg { c := &Cfg{}; mkv(s).fn(c); return c }

type Maker interface{ Make(string) *Cfg }
type m struct{}

func (m) Make(s string) *Cfg { c := &Cfg{}; mk(s).fn(c); return c }

func Def() Maker                      { return m{} }
func MadeThroughIface(s string) *Cfg { return Def().Make(s) }
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.27\n\nrequire example.com/third v0.0.0\n\nreplace example.com/third => ../third\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/third"
)

func sink(s string) { exec.Command("sh", "-c", s) }

type St struct{ f string }
type H struct{ F func(string) }

func closureOf(s *St) func(string)        { return func(v string) { s.f = v } }
func constOf(s *St) func(string)          { return func(v string) { s.f = "x" } }
func readerOf(s *St) func(string)         { return func(v string) { sink(s.f) } }
// One wrapper for each shape, so that each note is at a closure of its own.
func once(f func(string)) func(string)    { return func(v string) { f(v) } }
func twice(f func(string)) func(string)   { return func(v string) { f(v) } }
func reading(f func(string)) func(string) { return func(v string) { f(v) } }
func holdOf(s *St) *H                     { return &H{F: closureOf(s)} }
func use(h *H, v string)                  { h.F(v) }
func both(g func(string), s *St) func(string) {
	own := closureOf(s)
	return func(v string) { g(v); own(v) }
}

func heldF(w http.ResponseWriter, r *http.Request)      { s := &St{}; h := holdOf(s); h.F(r.FormValue("a")); exec.Command("sh", "-c", s.f) }
func heldElseF(w http.ResponseWriter, r *http.Request)  { s := &St{}; use(holdOf(s), r.FormValue("a")); exec.Command("sh", "-c", s.f) }
func given(s *St) func(string) { g := closureOf(s); return func(v string) { g(v) } }

func wrappedN(w http.ResponseWriter, r *http.Request)   { s := &St{}; once(closureOf(s))(r.FormValue("a")); sink(s.f) }
func twiceN(w http.ResponseWriter, r *http.Request)     { s := &St{}; twice(twice(closureOf(s)))(r.FormValue("a")); sink(s.f) }
func bothN(w http.ResponseWriter, r *http.Request) {
	a, b := &St{}, &St{}
	both(closureOf(a), b)(r.FormValue("a"))
	sink(a.f)
}
func localN(w http.ResponseWriter, r *http.Request) {
	s := &St{}
	g := closureOf(s)
	f := func(v string) { g(v) }
	f(r.FormValue("a"))
	sink(s.f)
}
func givenN(w http.ResponseWriter, r *http.Request) { s := &St{}; given(s)(r.FormValue("a")); sink(s.f) }
func selfF(w http.ResponseWriter, r *http.Request) {
	s := &St{}
	var rec func(string, int)
	rec = func(v string, n int) {
		s.f = v
		if n > 0 {
			rec(v, n-1)
		}
	}
	rec(r.FormValue("a"), 1)
	exec.Command("sh", "-c", s.f)
}
func noWriteC(w http.ResponseWriter, r *http.Request) { s := &St{}; reading(readerOf(s))(r.FormValue("a")) }

func intoN(w http.ResponseWriter, r *http.Request) {
	var out string
	third.New(third.WithV(r.FormValue("a")), third.Into(&out))
	sink(out)
}
func setterN(w http.ResponseWriter, r *http.Request) {
	var out string
	third.Setter(&out)(r.FormValue("a"))
	sink(out)
}
func intoConstC(w http.ResponseWriter, r *http.Request) {
	var out string
	third.New(third.WithV("x"), third.IntoConst(&out))
	sink(out)
}
func readOnlyC(w http.ResponseWriter, r *http.Request) {
	var out string
	third.New(third.WithV(r.FormValue("a")), third.ReadOnly(&out))
}
func madeValueN(w http.ResponseWriter, r *http.Request) { sink(third.MadeThroughValue(r.FormValue("a")).V) }
func madeIfaceN(w http.ResponseWriter, r *http.Request) { sink(third.MadeThroughIface(r.FormValue("a")).V) }
func funcValueF(w http.ResponseWriter, r *http.Request) {
	f := third.WithV
	exec.Command("sh", "-c", third.New(f(r.FormValue("a"))).V)
}

func main() {
	for _, h := range []http.HandlerFunc{
		heldF, heldElseF, wrappedN, twiceN, bothN, localN, givenN, selfF, noWriteC,
		intoN, setterN, intoConstC, readOnlyC, madeValueN, madeIfaceN, funcValueF,
	} {
		http.Handle("/", h)
	}
}
`)
	out := runIn(t, binary, app, nil, "analyze", "-dep-dir", "../third", "./...")
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	wantFound := []string{"example.com/app.funcValueF", "example.com/app.heldElseF", "example.com/app.heldF", "example.com/app.selfF"}
	if got := slices.Sorted(maps.Keys(sinkFuncs(rep))); !slices.Equal(got, wantFound) {
		t.Errorf("findings in %v, want %v", got, wantFound)
	}
	// The note of each N case is at the closure that calls (the project's), or at the case itself (a dependency's).
	want := []string{
		"once$1", "twice$1", "both$1", "localN$1", "given$1",
		"intoN", "setterN", "madeValueN", "madeIfaceN",
	}
	noted := map[string]bool{}
	for _, u := range rep.Uncertainties {
		if strings.HasPrefix(u.Detail, "capture_unbound") || strings.Contains(u.Detail, "that this closure captured writes") {
			noted[strings.TrimPrefix(u.Func, "example.com/app.")] = true
		}
	}
	slices.Sort(want)
	if got := slices.Sorted(maps.Keys(noted)); !slices.Equal(got, want) {
		t.Errorf("noted in %v, want %v", got, want)
	}
	if t.Failed() {
		t.Logf("%s", out)
	}
}
