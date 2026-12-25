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
	for _, clean := range []string{pair("useclean", "useclean"), pair("penv", "usecleanp")} {
		if !slices.Contains(without, clean) {
			t.Errorf("without rows: no finding %s in %v", clean, without)
		}
		if slices.Contains(sanitized, clean) {
			t.Errorf("sanitizer: the result is not clean: %s in %v", clean, sanitized)
		}
	}
}
