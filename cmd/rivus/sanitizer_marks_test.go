package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

const marksLib = `package lib

func Source() string          { return "" }
func Sink(s string)           {}
func SinkHTML(s string)       {}
func M1(s string) string      { return s }
func M2(s string) string      { return s }
func M3(s string) string      { return s }
func M4(s string) string      { return s }
func Escape(s string) string  { return s }
func OnEsc(s string) string   { return s }
func Rename(s string) string  { return s }
func Restore(s string) string { return s }
func Gate(s string) string    { return s }
func Clean(s string) string   { return s }
func Env() string             { return "" }
func EscEnv(s string) string  { return s }
func EscUser(s string) string { return s }
func JSUser(s string) string  { return s }
`

const marksRules = `
sources:
  - symbol: example.com/tmp/lib.Source
    labels: [user_input]
  - symbol: example.com/tmp/lib.Env
    labels: [env]
sinks:
  - symbol: example.com/tmp/lib.Sink
    category: command_injection
  - symbol: example.com/tmp/lib.SinkHTML
    category: xss
sanitizers:
  - {symbol: example.com/tmp/lib.M1, drops: [user_input], adds: [mark1], neutralises: []}
  - {symbol: example.com/tmp/lib.M2, drops: [user_input], adds: [mark2], neutralises: []}
  - {symbol: example.com/tmp/lib.M3, drops: [user_input], adds: [mark3], neutralises: []}
  - {symbol: example.com/tmp/lib.M4, drops: [user_input], adds: [mark4], neutralises: []}
  - {symbol: example.com/tmp/lib.Escape, drops: [user_input], adds: [escaped], neutralises: [xss]}
  - {symbol: example.com/tmp/lib.OnEsc, drops: [escaped], adds: [env_escaped], neutralises: []}
  - {symbol: example.com/tmp/lib.Rename, drops: [user_input], adds: [renamed]}
  - {symbol: example.com/tmp/lib.Restore, drops: [renamed], adds: [user_input]}
  - {symbol: example.com/tmp/lib.Gate, drops: [user_input]}
  - {symbol: example.com/tmp/lib.Clean, drops: [other], adds: [cleaned], neutralises: []}
  - {symbol: example.com/tmp/lib.EscEnv, drops: [env], adds: [shared], neutralises: []}
  - {symbol: example.com/tmp/lib.EscUser, drops: [token], adds: [shared], neutralises: []}
  - {symbol: example.com/tmp/lib.JSUser, drops: [token], adds: [js_done], neutralises: [xss]}
`

// Each function of marksMain that calls Source is a case. A name that ends in One does the same work as the name
// without it, all in one function.
const marksMain = `package main

import . "example.com/tmp/lib"

// a row with neutralises: [] marks, then a row without neutralises
func gateSink(s string)  { Sink(Gate(s)) }
func GateInCallee()      { gateSink(M1(Source())) }
func GateInCalleeOne()   { Sink(Gate(M1(Source()))) }
func marked() string     { return M1(Source()) }
func callsMarked()       { Sink(Gate(marked())) }
func markedOne()         { Sink(Gate(M1(Source()))) }
func markControl()       { gateless(M1(Source())) }
func gateless(s string)  { Sink(s) }
func markControlOne()    { Sink(M1(Source())) }

// four marks and the gate, done to a parameter
func fiveSink(s string)      { Sink(Gate(M4(M3(M2(M1(s)))))) }
func FiveGate()              { fiveSink(Source()) }
func FiveGateOne()           { Sink(Gate(M4(M3(M2(M1(Source())))))) }
func four(s string) string   { return M4(M3(M2(M1(s)))) }
func FourThenGate()          { gateSink(four(Source())) }
func FourThenGateOne()       { Sink(Gate(M4(M3(M2(M1(Source())))))) }
func fourSink(s string)      { Sink(M4(M3(M2(M1(s))))) }
func FourControl()           { fourSink(Source()) }
func FourControlOne()        { Sink(M4(M3(M2(M1(Source()))))) }

// a row with neutralises: [xss], then a row without neutralises
func escapeGateSink(s string) { Sink(Gate(Escape(s))) }
func EscapeGate()             { escapeGateSink(Source()) }
func EscapeGateOne()          { Sink(Gate(Escape(Source()))) }
func escaped(s string) string { return Escape(s) }
func EscapeThenGate()         { gateSink(escaped(Source())) }
func EscapeThenGateOne()      { Sink(Gate(Escape(Source()))) }
func escapeSink(s string)     { Sink(Escape(s)) }
func EscapeControl()          { escapeSink(Source()) }
func EscapeControlOne()       { Sink(Escape(Source())) }

// a fifth row that is not a gate: an HTML escape after four marks
func fifthEscape(s string) { SinkHTML(Escape(M4(M3(M2(M1(s)))))) }
func FifthEscape()         { fifthEscape(Source()) }
func FifthEscapeOne()      { SinkHTML(Escape(M4(M3(M2(M1(Source())))))) }
func fourHTML(s string)    { SinkHTML(M4(M3(M2(M1(s))))) }
func HTMLControl()         { fourHTML(Source()) }
func HTMLControlOne()      { SinkHTML(M4(M3(M2(M1(Source()))))) }

// rows that relabel, again and again, inside a recursion and in a loop
func again(s string, n int) string {
	if n == 0 {
		return s
	}
	return again(Restore(M1(Rename(s))), n-1)
}
func Recursion() { Sink(again(Source(), 3)) }
func RecursionOne() {
	s := Source()
	for range 3 {
		s = Restore(M1(Rename(s)))
	}
	Sink(s)
}

// one row that relabels, met three times across calls
func cycleInner(s string) { Sink(Rename(Restore(Rename(Escape(s))))) }
func cycleOuter(s string) { cycleInner(Rename(Clean(s))) }
func ThreeRenames()       { cycleOuter(Source()) }
func ThreeRenamesOne()    { Sink(Rename(Restore(Rename(Escape(Rename(Clean(Source()))))))) }

// rows whose order matters
func renameSink(s string) { Sink(Gate(Rename(s))) }
func RenameThenGate()     { renameSink(Source()) }
func RenameThenGateOne()  { Sink(Gate(Rename(Source()))) }
func onEscSink(s string)  { Sink(Gate(OnEsc(Escape(s)))) }
func DropOfAMark()        { onEscSink(Source()) }
func DropOfAMarkOne()     { Sink(Gate(OnEsc(Escape(Source())))) }

// two rows that add one label and drop different ones: a row that drops only one of those chains onto it or not by
// the order, and the value from Env is not one that JSUser touches. No row adds the labels these rows drop, and
// "token" sorts after "env", the order in which marks are applied.
func sharedSink(s string) { SinkHTML(EscEnv(JSUser(s))) }
func SharedAdd()          { sharedSink(Env()) }
func SharedAddOne()       { SinkHTML(EscEnv(JSUser(Env()))) }

func main() {
	SharedAdd(); SharedAddOne()
	GateInCallee(); GateInCalleeOne(); callsMarked(); markedOne(); markControl(); markControlOne()
	FiveGate(); FiveGateOne(); FourThenGate(); FourThenGateOne(); FourControl(); FourControlOne()
	EscapeGate(); EscapeGateOne(); EscapeThenGate(); EscapeThenGateOne(); EscapeControl(); EscapeControlOne()
	FifthEscape(); FifthEscapeOne(); HTMLControl(); HTMLControlOne()
	Recursion(); RecursionOne(); ThreeRenames(); ThreeRenamesOne(); RenameThenGate(); RenameThenGateOne(); DropOfAMark(); DropOfAMarkOne()
}
`

// A row without neutralises that drops the label a value was marked from hides the value, whatever marks other
// sanitizers gave it. A parameter remembers every row, however many, so work split into functions has the answer of
// the same work in one function.
func TestSanitizerWithoutNeutralisesHidesAMarkedValue(t *testing.T) {
	t.Skip("a model file cannot say a sanitizer that relabels one check or source label as another")
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", marksLib)
	w.write("rules.yaml", marksRules)
	w.write("main/main.go", marksMain)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "rules.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	// by the function that calls Source: the sink may be in a helper
	got := map[string][]string{}
	for _, f := range rep.Findings {
		for _, p := range f.Paths {
			fn := p.StepList()[0].Func
			fn = fn[strings.LastIndex(fn, ".")+1:]
			got[fn] = append(got[fn], f.Labels...)
		}
	}
	const four = "mark1&mark2&mark3&mark4"
	// split, in one function, and the labels of both ("": no finding)
	pairs := [][3]string{
		{"GateInCallee", "GateInCalleeOne", ""},
		{"callsMarked", "markedOne", ""},
		{"markControl", "markControlOne", "mark1"},
		{"FiveGate", "FiveGateOne", ""},
		{"FourThenGate", "FourThenGateOne", ""},
		{"FourControl", "FourControlOne", four},
		{"EscapeGate", "EscapeGateOne", ""},
		{"EscapeThenGate", "EscapeThenGateOne", ""},
		{"EscapeControl", "EscapeControlOne", "escaped"},
		{"FifthEscape", "FifthEscapeOne", ""},
		{"HTMLControl", "HTMLControlOne", four},
		{"Recursion", "RecursionOne", "user_input"},
		{"ThreeRenames", "ThreeRenamesOne", "renamed"},
		{"RenameThenGate", "RenameThenGateOne", "renamed"},
		{"DropOfAMark", "DropOfAMarkOne", "env_escaped"},
		{"SharedAdd", "SharedAddOne", "shared"},
	}
	want := map[string]string{}
	for _, p := range pairs {
		want[p[0]], want[p[1]] = p[2], p[2]
	}
	for fn := range got {
		if _, ok := want[fn]; !ok {
			t.Errorf("%s: a finding of no case", fn)
		}
	}
	for fn, labels := range want {
		slices.Sort(got[fn])
		if have := strings.Join(slices.Compact(got[fn]), ","); have != labels {
			t.Errorf("%s: labels %q, want %q", fn, have, labels)
		}
	}
}
