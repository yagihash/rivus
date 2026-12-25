package taint

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// The functions of ownRowsSrc are code of the project. Each line that a finding is expected at ends in a comment that
// names it.
const ownRowsSrc = `package zz

import "os"

type W struct{ s string }
type R struct{ m string }
type P struct{ v string }
type G struct{ in P }
type H struct{ v, other string }

func EnvA(m string) string  { return os.Getenv(m) } // env
func SinkA(m string) string { os.Remove(m); return m } // sinka
func (w *W) SetA(k string)  { w.s = os.Getenv(k) } // seta
func fill(r *R, m string)   { r.m = m }

func UseEnv() {
	os.Remove(EnvA("x")) // useenv
}

func UseSink() {
	SinkA(os.Getenv("y")) // usesink
}

func UseSet(a *W) {
	a.SetA("x")
	os.Remove(a.s) // useset
}

func UseFill(a *R, x string) {
	fill(a, "x")
	os.Remove(a.m) // usefill
}

func Clean(s string) string { os.Remove(s); return s } // clean
func CleanP(p *P) *P       { return p }

func (g *G) In() *P { return &g.in }

func UseIn(g *G) {
	g.In().v = os.Getenv("y") // inenv
	os.Remove(g.in.v)         // usein
}

func strip(s string) string { return s + "x" }

func CleanInto(dst *H, s string) {
	dst.v = strip(s)
	os.Remove(s) // intosink
}
func (h *H) SetClean(s string)      { h.v = strip(s) }
func CleanOne(dst *H, s string)     { dst.v, dst.other = strip(s), strip(s) }
func ScanClean(s string, d ...*string) { *d[0] = strip(s) }
func (g *G) CleanIn() *P            { return &g.in }
func Slice(d []string, s string)     { d[0] = strip(s) }
func MapC(d map[string]string, s string) { d["k"] = strip(s) }
func (h *H) Put(s string)            { h.v = strip(s) }

func UseSlice() {
	d := make([]string, 1)
	Slice(d, os.Getenv("y")) // sliceenv
	os.Remove(d[0])          // useslice
}

func UseMapC() {
	d := map[string]string{}
	MapC(d, os.Getenv("y")) // mapenv
	os.Remove(d["k"])       // usemap
}

func UsePut() {
	var h H
	h.Put(os.Getenv("y")) // putenv
	os.Remove(h.v)        // useput
}

func UseCleanInto() {
	var h H
	CleanInto(&h, os.Getenv("y")) // intoenv
	os.Remove(h.v)                // useinto
}

func UseSetClean() {
	var h H
	h.SetClean(os.Getenv("y")) // setenv
	os.Remove(h.v)             // usesetclean
}

func UseCleanOne() {
	var h H
	CleanOne(&h, os.Getenv("y")) // oneenv
	os.Remove(h.v)               // useone
	os.Remove(h.other)           // useother
}

func UseScanClean() {
	var a string
	ScanClean(os.Getenv("y"), &a) // scanenv
	os.Remove(a)                  // usescan
}

func UseCleanIn() {
	g := &G{}
	g.in.v = os.Getenv("y") // cleaninenv
	os.Remove(g.CleanIn().v) // usecleanin
}

func UseClean() {
	os.Remove(Clean(os.Getenv("y"))) // useclean
}

func UseCleanP() {
	p := &P{os.Getenv("y")} // penv
	os.Remove(CleanP(p).v) // usecleanp
}
`

const ownRowsSources = `ruleset: t/own
sources:
  - {symbol: os.Getenv, kind: call_result, labels: [user_input]}
  - {symbol: zz.fill, kind: param, params: [1], labels: [user_input]}
sinks:
  - {symbol: os.Remove, args: [0], category: path, accepts: [user_input]}
`

const ownRowsRows = `propagators:
  - {symbol: zz.EnvA, flows: [{from: args, to: result}]}
  - {symbol: zz.SinkA, flows: [{from: args, to: result}]}
  - {symbol: "(*zz.W).SetA", flows: [{from: arg1, to: arg0}]}
  - {symbol: zz.fill, flows: [{from: arg1, to: arg0}]}
  - {symbol: "(*zz.G).In", flows: [{from: recv, to: result}]}
`

const ownRowsSanitizers = `sanitizers:
  - {symbol: zz.Clean, drops: [user_input]}
  - {symbol: zz.CleanP, drops: [user_input]}
  - {symbol: zz.CleanInto, drops: [user_input], flows: [{from: arg1, to: arg0}]}
  - {symbol: "(*zz.H).SetClean", drops: [user_input], flows: [{from: arg0, to: recv}]}
  - {symbol: zz.CleanOne, drops: [user_input], flows: [{from: arg1, to: "arg0.value"}]}
  - {symbol: zz.ScanClean, drops: [user_input], flows: [{from: arg0, to: varargs}]}
  - {symbol: "(*zz.G).CleanIn", drops: [user_input]}
  - {symbol: zz.Slice, drops: [user_input], flows: [{from: arg1, to: "arg0[]"}]}
  - {symbol: zz.MapC, drops: [user_input], flows: [{from: arg1, to: "arg0[]"}]}
  - {symbol: "(*zz.H).Put", drops: [user_input], flows: [{from: arg0, to: recv.content}]}
`

// A model row for a function of the project adds to what its body does in a direct call: no finding that there is
// without the row is lost with it. A sanitizer row still keeps what its function returns clean, and the sinks in the
// body are reached all the same.
func TestModelRowOfAProjectFunctionKeepsItsBody(t *testing.T) {
	lines := map[string]int{}
	for i, l := range strings.Split(ownRowsSrc, "\n") {
		if _, name, ok := strings.Cut(l, "// "); ok {
			lines[name] = i + 1
		}
	}
	pair := func(source, sink string) string {
		return fmt.Sprintf("%d->%d", lines[source], lines[sink])
	}
	findings := func(yaml string) []string {
		rules, err := model.Parse(strings.NewReader(yaml), "t.yaml")
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range runGo(t, ownRowsSrc, model.Merge(rules), nil, 1).Findings {
			out = append(out, fmt.Sprintf("%d->%d", f.Source.Position.Line, f.Sink.Position.Line))
		}
		sort.Strings(out)
		return slices.Compact(out)
	}
	without := findings(ownRowsSources)
	with := findings(ownRowsSources + ownRowsRows)
	for _, want := range []string{
		pair("env", "useenv"),
		pair("usesink", "sinka"),
		pair("seta", "useset"),
		pair("inenv", "usein"),
	} {
		if !slices.Contains(without, want) {
			t.Errorf("without rows: no finding %s in %v", want, without)
		}
	}
	// the source of fill is its parameter: the finding is at the sink that reads what it filled
	usefill := fmt.Sprintf("->%d", lines["usefill"])
	if !slices.ContainsFunc(without, func(f string) bool { return strings.HasSuffix(f, usefill) }) {
		t.Errorf("without rows: no finding at line %d in %v", lines["usefill"], without)
	}
	for _, f := range without {
		if !slices.Contains(with, f) {
			t.Errorf("with rows: the finding %s is lost: %v", f, with)
		}
	}
	sanitized := findings(ownRowsSources + ownRowsSanitizers)
	if want := pair("useclean", "clean"); !slices.Contains(sanitized, want) {
		t.Errorf("sanitizer: the sink in the body is not reached: no %s in %v", want, sanitized)
	}
	// a write of the body outside the places that the row writes is followed (a row that names a part does not name the whole)
	for _, want := range []string{pair("intoenv", "intosink"), pair("oneenv", "useone"), pair("oneenv", "useother")} {
		if !slices.Contains(sanitized, want) {
			t.Errorf("sanitizer: no finding %s in %v", want, sanitized)
		}
	}
	for _, clean := range []string{pair("useclean", "useclean"), pair("penv", "usecleanp"), pair("intoenv", "useinto"),
		pair("setenv", "usesetclean"), pair("scanenv", "usescan"), pair("cleaninenv", "usecleanin"),
		pair("sliceenv", "useslice"), pair("mapenv", "usemap"), pair("putenv", "useput")} {
		if !slices.Contains(without, clean) {
			t.Errorf("without rows: no finding %s in %v", clean, without)
		}
		if slices.Contains(sanitized, clean) {
			t.Errorf("sanitizer: the result is not clean: %s in %v", clean, sanitized)
		}
	}
}

// The place a sanitizer's row writes covers what is below it, and "[]" there stands for any one element or key. Not the other
// way: a row that names one key says nothing of a write to any key.
func TestPathCovers(t *testing.T) {
	for _, c := range []struct {
		place, path string
		want        bool
	}{
		{"", "/v", true},
		{"/[]", "/[0]", true},
		{"/[]", "/[=s:k]/v", true},
		{"/*/[]", "/*/[=s:k]", true},
		{"/[]", "/v", false},
		{"/[]", "", false},
		{"/[=s:k]", "/[]", false},
		{"/[=s:k]", "/[=s:other]", false},
		{"/v", "/vv", false},
	} {
		if got := pathCovers(c.place, c.path); got != c.want {
			t.Errorf("pathCovers(%q, %q) = %v", c.place, c.path, got)
		}
	}
}
