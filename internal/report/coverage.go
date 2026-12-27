package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// CoverageSchemaVersion identifies the format of Coverage.
const CoverageSchemaVersion = "rivus.coverage/1"

// SymbolCoverage is one function or interface method whose behaviour rivus
// had to guess, and how much that guess matters.
type SymbolCoverage struct {
	Symbol string `json:"symbol"`
	Kind   string `json:"kind"`
	// Package is the unit of the symbol (a Go package, a Dart package or SDK library, a Rust crate); "" when it has none.
	Package        string `json:"package"`
	AttributableTo string `json:"attributable_to"`
	// Calls is the number of call sites in the analysed code.
	Calls int `json:"calls"`
	// Functions is the number of analysed functions that make such calls.
	Functions int `json:"functions"`
	// Findings is the number of findings whose path goes through such a
	// call: for them, a model decides what rivus reports. This is the
	// number to sort by.
	Findings int `json:"findings"`
	// StoppedCalls is the number of those calls where data of a source reaches the receiver or an argument and goes no further:
	// with no model nothing is written into them, and no result that is read carries the data on. 0 when not measured.
	StoppedCalls int `json:"stopped_calls"`
	// Stub is an entry of a model file to start from. The flows are a
	// placeholder: how taint moves through the function has to be decided by
	// a person (or a reviewed LLM answer).
	Stub string `json:"stub,omitempty"`
	// lang is the language of the code that makes the calls: the one of the model file that Stub goes in.
	lang ir.Lang
}

// PackageCoverage is the calls with no model of one package.
type PackageCoverage struct {
	Package string `json:"package"`
	// Symbols and Calls are the numbers of symbols with no model and of their call sites.
	Symbols      int `json:"symbols"`
	Calls        int `json:"calls"`
	StoppedCalls int `json:"stopped_calls"`
	// Findings is the number of findings whose path goes through a call of one of them.
	Findings int `json:"findings"`
}

// Coverage lists the library functions and interface methods without a
// model, most useful first.
type Coverage struct {
	SchemaVersion string `json:"schema_version"`
	// Incomplete and IncompleteReasons are those of the analysis that the list comes from (summary.* of "analyze"):
	// when it is true, the list holds only what was reached before the run stopped, not all that lacks a model. Always in
	// the output, also for a saved index (the exit code of a saved index stays 0); the reasons are an array, never null.
	Incomplete        bool             `json:"incomplete"`
	IncompleteReasons []string         `json:"incomplete_reasons"`
	Symbols           []SymbolCoverage `json:"symbols"`
	// Packages is the same calls by package, the most calls first.
	Packages []PackageCoverage `json:"packages"`
	// StoppedMeasured is false for a saved index, which does not say which calls stop a flow: Stopped is empty then.
	StoppedMeasured bool `json:"stopped_measured"`
	// Stopped lists the symbols that stop a flow (stopped_calls > 0), the most such calls first: the models to write next.
	Stopped []SymbolCoverage `json:"stopped"`
	// NoSymbol counts uncertain calls that have no symbol, such as calls of
	// function values: no model can be written for them.
	NoSymbol int `json:"no_symbol"`
	// Total is the number of uncertainties of the kinds a model can resolve.
	Total int `json:"total"`
	// Stale is true when the answer was asked for with -stale of a graph file that is old: StaleReasons are the differences.
	Stale        bool     `json:"stale,omitempty"`
	StaleReasons []string `json:"stale_reasons,omitempty"`
}

// modelable says whether writing a model resolves the uncertainty.
func modelable(u *taint.Uncertainty) bool {
	switch u.Kind {
	case taint.KindUnmodeledLibraryCall, taint.KindReflection:
		return true
	case taint.KindDynamicDispatch:
		// Only when no implementation is known: the implementations are
		// outside the loaded code, so a model for the interface method
		// stands in for them.
		return len(u.Candidates) == 0 && !strings.HasPrefix(u.Detail, "expansion_limit")
	}
	return false
}

// StubForm is how the entry that a stub is can be written beside the model rows that there are.
type StubForm int

const (
	// StubFunction is a row of its own: no file has one, or one that loses nothing when it is replaced.
	StubFunction StubForm = iota
	// StubExtend adds to the row that there is: a row of its own would replace it, with its sources, sinks and checks.
	StubExtend
	// StubNothing is no entry: the row says `moves: none`, which cannot be added to, and more that a replacement would lose.
	StubNothing
	// StubChecked is no entry: the row has a check on only a part of what a flow of the stub writes to, and the file that
	// adds such a flow is refused.
	StubChecked
)

// StubForms says the form of the stub of a function of a language, whose flows write to the places of to.
type StubForms func(lang ir.Lang, function string, to []string) StubForm

// Coverage computes the model coverage of the analysed code, with stubs in the forms that forms says (nil: no file has
// a row for any function).
func (r *Report) Coverage(forms StubForms) *Coverage {
	type key struct{ kind, symbol string }
	type acc struct {
		sym   SymbolCoverage
		funcs map[string]bool
	}
	by := map[key]*acc{}
	// A model file has one row for a function, so what the calls say of its operands is gathered by symbol, over the kinds.
	shapes := map[string]*shape{}
	inc, reasons := r.IncompleteState()
	out := &Coverage{SchemaVersion: CoverageSchemaVersion, Incomplete: inc, IncompleteReasons: reasons, Symbols: []SymbolCoverage{},
		Packages: []PackageCoverage{}, StoppedMeasured: r.FlowStopsMeasured, Stopped: []SymbolCoverage{}}
	for _, u := range r.Uncertainties {
		if !modelable(u) {
			continue
		}
		out.Total++
		if u.Symbol == "" {
			out.NoSymbol++
			continue
		}
		k := key{u.Kind, u.Symbol}
		a := by[k]
		if a == nil {
			a = &acc{sym: SymbolCoverage{Symbol: u.Symbol, Kind: u.Kind, Package: UnitOf(u.Symbol), AttributableTo: u.AttributableTo,
				lang: ir.LangOf(ir.FuncID(u.Func))}, funcs: map[string]bool{}}
			by[k] = a
		}
		a.sym.Calls++
		if u.StopsFlow {
			a.sym.StoppedCalls++
		}
		a.funcs[u.Func] = true
		if shapes[u.Symbol] == nil {
			shapes[u.Symbol] = &shape{}
		}
		shapes[u.Symbol].add(u, a.sym.lang == ir.LangRust)
	}
	for _, f := range r.Findings {
		seen := map[key]bool{}
		for _, u := range f.Uncertainties {
			k := key{u.Kind, u.Symbol}
			if a := by[k]; a != nil && !seen[k] {
				seen[k] = true
				a.sym.Findings++
			}
		}
	}
	for _, a := range by {
		a.sym.Functions = len(a.funcs)
		lines, to := flows(shapes[a.sym.Symbol])
		form := StubFunction
		if forms != nil {
			form = forms(a.sym.lang, a.sym.Symbol, to)
		}
		a.sym.Stub = stub(a.sym.Symbol, lines, form)
		out.Symbols = append(out.Symbols, a.sym)
	}
	sort.Slice(out.Symbols, func(i, j int) bool {
		a, b := out.Symbols[i], out.Symbols[j]
		if a.Findings != b.Findings {
			return a.Findings > b.Findings
		}
		if a.Calls != b.Calls {
			return a.Calls > b.Calls
		}
		return a.Symbol < b.Symbol
	})
	out.Packages = r.packageCoverage(out.Symbols)
	for _, s := range out.Symbols {
		if s.StoppedCalls > 0 {
			out.Stopped = append(out.Stopped, s)
		}
	}
	sort.SliceStable(out.Stopped, func(i, j int) bool {
		a, b := out.Stopped[i], out.Stopped[j]
		if a.StoppedCalls != b.StoppedCalls {
			return a.StoppedCalls > b.StoppedCalls
		}
		if a.Calls != b.Calls {
			return a.Calls > b.Calls
		}
		return a.Symbol < b.Symbol
	})
	return out
}

// packageCoverage adds up the symbols by package. A finding counts once for a package, however many of its symbols it goes through.
func (r *Report) packageCoverage(symbols []SymbolCoverage) []PackageCoverage {
	by := map[string]*PackageCoverage{}
	listed := map[[2]string]bool{}
	for _, s := range symbols {
		p := by[s.Package]
		if p == nil {
			p = &PackageCoverage{Package: s.Package}
			by[s.Package] = p
		}
		p.Symbols++
		p.Calls += s.Calls
		p.StoppedCalls += s.StoppedCalls
		listed[[2]string{s.Kind, s.Symbol}] = true
	}
	for _, f := range r.Findings {
		seen := map[string]bool{}
		for _, u := range f.Uncertainties {
			if pkg := UnitOf(u.Symbol); listed[[2]string{u.Kind, u.Symbol}] && !seen[pkg] {
				seen[pkg] = true
				by[pkg].Findings++
			}
		}
	}
	out := make([]PackageCoverage, 0, len(by))
	for _, p := range by {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Calls != b.Calls {
			return a.Calls > b.Calls
		}
		if a.StoppedCalls != b.StoppedCalls {
			return a.StoppedCalls > b.StoppedCalls
		}
		return a.Package < b.Package
	})
	return out
}

// Truncate cuts each list to its first n rows (0: all of them).
func (c *Coverage) Truncate(n int) {
	if n <= 0 {
		return
	}
	c.Symbols = c.Symbols[:min(n, len(c.Symbols))]
	c.Packages = c.Packages[:min(n, len(c.Packages))]
	c.Stopped = c.Stopped[:min(n, len(c.Stopped))]
}

// shape is what the calls of a symbol say about the operands: the receiver, and the arguments by position.
type shape struct {
	known   bool // a call said the types of its operands
	recv    bool
	recvPtr bool
	// selfFirst: the receiver is arg0 too (Rust)
	selfFirst bool
	args      []operandShape
}

type operandShape struct {
	writable bool // a pointer, a slice, a map, an interface: something a function can write into
	seen     int
	ctxSeen  int
	class    string
}

// contextType is the type of an argument that never carries data and is never written to.
const contextType = "context.Context"

// add takes in what one call says. selfFirst is for Rust, whose model files count self as arg0: a call through a trait
// has it apart from the other operands, so those are moved by one.
func (sh *shape) add(u *taint.Uncertainty, selfFirst bool) {
	if u.Recv == nil && len(u.Operands) == 0 {
		return
	}
	sh.known = true
	first := 0
	if u.Recv != nil {
		if selfFirst {
			sh.selfFirst, first = true, 1
		}
		sh.recv = true
		sh.recvPtr = sh.recvPtr || u.Recv.Class == "pointer" || u.Recv.Class == "interface" || u.Recv.Class == "container"
	}
	for len(sh.args) < first+len(u.Operands) {
		sh.args = append(sh.args, operandShape{})
	}
	for i, o := range u.Operands {
		a := &sh.args[first+i]
		a.seen++
		if string(o.Type) == contextType {
			a.ctxSeen++
			continue
		}
		switch o.Class {
		case "pointer", "container", "interface", "other", "":
			a.writable = true
			if a.class == "" || a.class == "other" {
				a.class = string(o.Class)
			}
		}
	}
}

// stub is the start of an entry of a model file for the symbol, in the form that is given. Its flows replace what the analysis does for a call that has
// no model: the receiver and the arguments flow to the result, and the memory the arguments point to is read as
// unknown (a function that is not read may write into what it is given). The stub keeps both: the receiver and the
// arguments flow to `results`, every result (`result` is the first result only, so a function that returns
// `(value, error)` would lose the flow into the error), and into each argument that can be written into (a pointer, a
// slice, a map, an interface: from the type of the operand at the calls; a string or a number cannot) and into the
// receiver when it is a pointer, an interface, a slice or a map, so that putting every stub in loses no finding (it can add some). A
// `context.Context` is left out of the writes (it stays a source of the results). A row that names an argument says in a comment to delete it when the
// function does not write there: a shared object (a mux, a client, a configuration) that is kept adds findings.
// TestModelsCoverageStubsLoseNoFinding: the first stub left the receiver out, and then left the writes into the
// arguments out; 3 and 2 of the 27 findings of testdata/gcp went.
func stub(symbol, flows string, form StubForm) string {
	const todo = "moves:  # TODO: check how taint moves; `results` is every result (`result` is the first only)\n"
	switch form {
	case StubNothing:
		return fmt.Sprintf("  # no entry for %q: a model row says `moves: none` and more, so no flow can be added to it\n", symbol)
	case StubChecked:
		return fmt.Sprintf("  # no entry for %q: a model row has a check on only a part of what a flow here would write to (a check at `result` beside `to: results`), so that flow cannot be added to it; to add one, write it to the place that is checked\n", symbol)
	case StubFunction:
		return fmt.Sprintf("  - function: %q\n    %s", symbol, todo) + flows
	}
	// under `add:`, two columns further in
	var b strings.Builder
	fmt.Fprintf(&b, "  - extend: %q\n    add:\n      %s", symbol, todo)
	for line := range strings.Lines(flows) {
		b.WriteString("  " + line)
	}
	return b.String()
}

// flows are the rows of the stub, as they stand under `moves:` of a `function:` entry, and the places that they write to.
func flows(sh *shape) (string, []string) {
	var b strings.Builder
	var dests []string
	flow := func(from, to, note string) {
		fmt.Fprintf(&b, "      - {from: %s, to: %s}%s\n", from, to, note)
		dests = append(dests, to)
	}
	if !sh.known {
		// the types of the operands are not known (an index of an older version): the wide row, which loses nothing
		flow("recv", "results", "")
		flow("args", "results", "")
		b.WriteString("      # types unknown: this writes into every argument; name the ones the function writes into (to: arg1) and delete this\n")
		flow("recv", "args", "")
		flow("args", "args", "")
		return b.String(), dests
	}
	// the arguments that carry data into a write: all of them but the contexts
	var srcs []string
	ctx := false
	for i, a := range sh.args {
		if a.ctxSeen == a.seen && a.seen > 0 {
			ctx = true
			continue
		}
		if a.seen == 0 { // the place of self, at calls that have it apart
			continue
		}
		srcs = append(srcs, fmt.Sprintf("arg%d", i))
	}
	if !ctx {
		srcs = []string{"args"}
	}
	if sh.recv {
		flow("recv", "results", "")
	}
	// The context stays a source of the results: a context made from the request is how the taint of a request
	// reaches what a call of a client gives back (testdata/gcp: 3 of the 27 findings go through `r.Context()`), and
	// leaving it out loses them. It is left out of the writes, where it only spreads the taint to every holder of it.
	flow("args", "results", "")
	for i, a := range sh.args {
		if !a.writable || (a.ctxSeen == a.seen && a.seen > 0) {
			continue
		}
		fmt.Fprintf(&b, "      # writes into arg%d (%s): delete these lines if the function does not write into it; a shared object (router, client, configuration) kept here adds many findings\n", i, orNone(a.class))
		if sh.recv && !(sh.selfFirst && i == 0) { // not the receiver into itself
			flow("recv", fmt.Sprintf("arg%d", i), "")
		}
		for _, f := range srcs {
			flow(f, fmt.Sprintf("arg%d", i), "")
		}
	}
	if sh.recv && sh.recvPtr {
		b.WriteString("      # writes into the receiver (a pointer, an interface, a slice or a map: a value receiver is a copy and is not written): delete these lines if the function does not write into it\n")
		for _, f := range srcs {
			flow(f, "recv", "")
		}
	}
	return b.String(), dests
}

func orNone(c string) string {
	if c == "" {
		return "type unknown"
	}
	return c
}

// stubHeader explains the file that YAML writes. The examples are keys of a model file.
const stubHeader = `# Every flow below is a placeholder: decide how taint moves through the
# function, then remove the TODO.
# An "extend:" entry adds to the row that a model file already has for the function: written as "function:", it would
# replace that row. With -db, which rows there are is judged from the flags of this command, not from those of the index.
# A function that registers a handler (a router) and hands it what it took from the request: the parameters of the
# handler are a source, not a flow. Add callbacks to the entry of the function, like this (function_at is the argument
# that is the handler; at is the first of its parameters that is input, and every one after it; in an "extend:" entry
# it goes under add:), and keep the flows below for what the function does with its arguments:
#   callbacks:
#     - function_at: arg1
#       value_from: [{label: http.request, at: arg1...}]
# A function that calls a function it is given: add calls to its entry, like this:
#   calls:
#     - {function_at: arg1, with: [arg0], return_to: result}
# In a built-in model, a call of a row of a package (not the standard library) says checked_by: cell, and a test cell
# that goes through it is the check.
`

// YAML renders the first n symbols as a model file to fill in. A model file is of one language: the file is of the
// language of the first symbol, and each other language follows as a whole file of its own, commented out.
func (c *Coverage) YAML(n int) string {
	var b strings.Builder
	b.WriteString("# Generated by \"rivus models coverage -yaml\", most useful first.\n")
	if c.Stale {
		b.WriteString("# stale: true. The graph file is old:\n")
		for _, r := range c.StaleReasons {
			fmt.Fprintf(&b, "#   %q\n", r)
		}
	}
	b.WriteString(stubHeader)
	symbols := c.Symbols
	if n > 0 {
		symbols = symbols[:min(n, len(symbols))]
	}
	// the symbols of one function (one for each kind) share one entry: the counts of each, then the entry
	var langs []ir.Lang
	functions := map[ir.Lang][]string{}
	counts, stubs := map[string]string{}, map[string]string{}
	for _, s := range symbols {
		if _, ok := stubs[s.Symbol]; !ok {
			if functions[s.lang] == nil {
				langs = append(langs, s.lang)
			}
			functions[s.lang] = append(functions[s.lang], s.Symbol)
			stubs[s.Symbol] = s.Stub
		}
		counts[s.Symbol] += fmt.Sprintf("  # %s: %d calls, %d findings\n", s.Kind, s.Calls, s.Findings)
	}
	entries := func(l ir.Lang) string {
		var e strings.Builder
		for _, f := range functions[l] {
			e.WriteString(counts[f] + stubs[f])
		}
		// a list of comments alone is not a list
		if !strings.Contains("\n"+e.String(), "\n  - ") {
			return "entries: []\n" + e.String()
		}
		return "entries:\n" + e.String()
	}
	if len(langs) == 0 {
		b.WriteString("model: myorg/models\nlanguage: go\nentries: []\n")
		return b.String()
	}
	if len(langs) > 1 {
		b.WriteString("# The calls are of more than one language, and a model file is of one. This file is of the first; after it,\n")
		b.WriteString("# each other language is a whole file: save its lines as a file of its own and take the leading \"# \" off.\n")
	}
	fmt.Fprintf(&b, "model: myorg/models\nlanguage: %s\n%s", langs[0], entries(langs[0]))
	for _, l := range langs[1:] {
		file := fmt.Sprintf("model: myorg/models-%s\nlanguage: %s\n%s", l, l, entries(l))
		fmt.Fprintf(&b, "\n# ---- another file: %s ----\n", l)
		for line := range strings.Lines(file) {
			b.WriteString("# " + line)
		}
	}
	return b.String()
}
