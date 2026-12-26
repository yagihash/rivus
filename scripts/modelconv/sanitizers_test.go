package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

func madeSanitizers(language string, rows ...model.Sanitizer) *model.RuleSet {
	for i := range rows {
		rows[i].Provenance = model.Provenance{Origin: model.OriginBuiltin}
	}
	return &model.RuleSet{Name: "rivus/" + language + "/made@1", Origin: "builtin:" + language + "-made.yaml", Sanitizers: rows}
}

// mark is a sanitizer that no rule hides on.
func mark(symbol string, flows ...model.Flow) model.Sanitizer {
	return model.Sanitizer{Symbol: symbol, Drops: []string{"user_input"}, Adds: []string{"html_escaped"}, Neutralises: &[]string{}, Flows: flows}
}

// Every bundled sanitizer is converted, and says what it says now. The one difference is a place that two flows write to,
// of which one has no caveat: a check is at a place, so that flow gets the caveat of the other one too.
func TestBundledSanitizersSayTheSame(t *testing.T) {
	embedded, all, _ := readBack(t)
	rows := 0
	var gained []string
	for i, rs := range embedded {
		for _, s := range rs.Sanitizers {
			rows++
			j := slices.IndexFunc(all[i].done.Sanitizers, func(d model.Sanitizer) bool { return d.Symbol == s.Symbol })
			if j < 0 {
				t.Errorf("%s: not converted", s.Symbol)
				continue
			}
			d := all[i].done.Sanitizers[j]
			d.Flows = slices.Clone(d.Flows)
			want := s
			want.Flows = slices.Clone(s.FlowsFor(true))
			if len(want.Flows) == len(d.Flows) {
				for k, f := range want.Flows {
					if f.ContextDependent == "" && d.Flows[k].ContextDependent != "" {
						gained = append(gained, s.Symbol+" "+f.From)
						d.Flows[k].ContextDependent = ""
					}
				}
			}
			if !reflect.DeepEqual(want, d) {
				t.Errorf("%s:\nwant %+v\n got %+v", s.Symbol, want, d)
			}
		}
	}
	if rows != 12 {
		t.Errorf("%d sanitizers, want 12", rows)
	}
	want := []string{"dart:convert#HtmlEscape.convert recv", "encoding/json.MarshalIndent arg1", "encoding/json.MarshalIndent arg2"}
	slices.Sort(gained)
	if !slices.Equal(gained, want) {
		t.Errorf("flows that gain a caveat: %v, want %v", gained, want)
	}
}

// The keys of a sanitizer, together and beside the other rows of its function, mean the same after the conversion.
func TestSanitizerKeysMeanTheSame(t *testing.T) {
	const note = "safe in a string only"
	noted := model.Flow{From: "arg0", To: "result0", ContextDependent: note}
	two := mark("a.F", noted, model.Flow{From: "arg1", To: "arg2", Approximate: "a guess"})
	two.Drops = []string{"file_content", "user_input"}
	two.Adds = []string{"html_escaped", "js_escaped"}
	two.Rationale = "why"
	other := mark("a.F", model.Flow{From: "arg1", To: "arg2"})
	other.Adds = []string{"url_encoded"}
	for name, rs := range map[string]*model.RuleSet{
		"every key":            madeSanitizers("go", two),
		"no flows":             madeSanitizers("go", mark("a.F")),
		"a key of each shape":  madeSanitizers("go", mark("a.F", model.Flow{From: "args", To: "result", KeepShape: true})),
		"two rows, two places": madeSanitizers("go", mark("a.F", noted), other),
		"beside a propagator": {Name: "rivus/go/made@1", Origin: "builtin:go-made.yaml",
			Sanitizers: []model.Sanitizer{mark("a.F", noted)},
			Propagators: []model.Propagator{{Provenance: model.Provenance{Origin: model.OriginBuiltin}, Symbol: "a.F",
				Flows: []model.Flow{{From: "arg1", To: "arg2"}}, Calls: []model.CallRow{{Fn: "arg3", Ret: "arg4"}}, Reorders: true}}},
	} {
		t.Run(name, func(t *testing.T) {
			all, read := convertAndRead(t, []*model.RuleSet{rs})
			if len(all[0].left) > 0 {
				t.Fatalf("not converted: %v", all[0].left)
			}
			done := all[0].done
			if len(done.Sanitizers) != len(rs.Sanitizers) {
				t.Fatalf("converted: %+v", done.Sanitizers)
			}
			for _, e := range provenanceDiffs([]*model.RuleSet{done}, read) {
				t.Error(e)
			}
			w, g := merged(t, []*model.RuleSet{done}), merged(t, read)
			for k := range w {
				if !reflect.DeepEqual(w[k], g[k]) {
					diff(t, k, w[k], g[k])
				}
			}
		})
	}
}

// A flow to a place that no flow with a caveat writes to gets none.
func TestSanitizerCaveatStaysAtItsPlace(t *testing.T) {
	const note = "safe in a string only"
	rs := madeSanitizers("go", mark("a.F", model.Flow{From: "arg0", To: "result0", ContextDependent: note},
		model.Flow{From: "arg1", To: "result"}, model.Flow{From: "arg1", To: "arg2"}))
	_, read := convertAndRead(t, []*model.RuleSet{rs})
	got := map[string]string{}
	for _, f := range read[0].Sanitizers[0].Flows {
		got[f.From+" "+f.To] = f.ContextDependent
	}
	if want := (map[string]string{"arg0 result0": note, "arg1 result": note, "arg1 arg2": ""}); !reflect.DeepEqual(got, want) {
		t.Errorf("caveats: got %q, want %q", got, want)
	}
}

// In a file that reads implementations, a model file marks every function with moves so, and a rule file those with a
// propagator: a sanitizer without one cannot be said, and one beside a propagator can.
func TestSanitizerOfAFileThatReadsImpls(t *testing.T) {
	rs := madeSanitizers("rust", mark("a::alone", model.Flow{From: "arg0", To: "result"}), mark("a::beside", model.Flow{From: "arg0", To: "result"}))
	rs.ReadImpls = true
	rs.Propagators = []model.Propagator{{Provenance: model.Provenance{Origin: model.OriginBuiltin}, Symbol: "a::beside",
		Flows: []model.Flow{{From: "arg1", To: "arg2"}}}}
	all, _ := convertAndRead(t, []*model.RuleSet{rs})
	if want := (counts{"read_impls": 1}); !reflect.DeepEqual(all[0].left, want) {
		t.Errorf("not converted: got %v, want %v", all[0].left, want)
	}
	if done := all[0].done.Sanitizers; len(done) != 1 || done[0].Symbol != "a::beside" {
		t.Errorf("converted: %+v", done)
	}
}

// A sanitizer that a model file cannot say is counted by what stops it and left out as a whole.
func TestSanitizersThatCannotBeSaid(t *testing.T) {
	flow := model.Flow{From: "arg0", To: "result"}
	with := func(edit func(*model.Sanitizer)) model.Sanitizer {
		s := mark("a.F", flow)
		edit(&s)
		return s
	}
	propagator := func(p model.Propagator) []model.Propagator {
		p.Symbol = "a.F"
		return []model.Propagator{p}
	}
	for name, c := range map[string]struct {
		language    string
		rows        []model.Sanitizer
		propagators []model.Propagator
		want        counts
	}{
		"hides from every rule": {rows: []model.Sanitizer{with(func(s *model.Sanitizer) { s.Neutralises = nil })},
			want: counts{"no neutralises": 1}},
		"hides from a rule": {rows: []model.Sanitizer{with(func(s *model.Sanitizer) { s.Neutralises = &[]string{"xss"} })},
			want: counts{"neutralises": 1}},
		"keys of expansion together": {rows: []model.Sanitizer{with(func(s *model.Sanitizer) {
			s.Match, s.MaxImplementations, s.AllowSanitizerExpansion = model.MatchImplementations, 3, true
		})}, want: counts{"match": 1, "max_implementations": 1, "allow_sanitizer_expansion": 1}},
		"labels without a name": {rows: []model.Sanitizer{with(func(s *model.Sanitizer) { s.Drops, s.Adds = []string{"*"}, []string{"mine"} })},
			want: counts{"drops *": 1, "adds mine": 1}},
		"neither drops nor adds": {rows: []model.Sanitizer{with(func(s *model.Sanitizer) { s.Drops, s.Adds = nil, nil })},
			want: counts{"no drops": 1, "no adds": 1}},
		"two caveats": {rows: []model.Sanitizer{mark("a.F", model.Flow{From: "arg0", To: "result", ContextDependent: "a"},
			model.Flow{From: "arg1", To: "result", ContextDependent: "b"})}, want: counts{"context_dependent": 1}},
		"two caveats on result and result0": {rows: []model.Sanitizer{mark("a.F", model.Flow{From: "arg0", To: "result0", ContextDependent: "a"},
			model.Flow{From: "arg1", To: "result", ContextDependent: "b"})}, want: counts{"context_dependent": 1}},
		"a flow from content": {rows: []model.Sanitizer{mark("a.F", model.Flow{From: "recv.content", To: "result"})},
			want: counts{"flows from .content": 1}},
		"a place inside another": {rows: []model.Sanitizer{mark("a.F", flow, model.Flow{From: "arg1", To: "result[]"})},
			want: counts{"flows to a part of another": 1}},
		"a place where no check can be": {rows: []model.Sanitizer{mark("a.F", model.Flow{From: "arg0", To: "result.Some.0.1"})},
			want: counts{"flows to a place without a check": 1}},
		"a propagator writes there": {rows: []model.Sanitizer{mark("a.F", flow)},
			propagators: propagator(model.Propagator{Flows: []model.Flow{{From: "arg1", To: "result"}}}),
			want:        counts{"flows where a propagator of the function moves": 1}},
		"a call returns there": {rows: []model.Sanitizer{mark("a.F", flow)},
			propagators: propagator(model.Propagator{Calls: []model.CallRow{{Fn: "arg1", With: model.WithList{"arg0"}, Ret: "result"}}}),
			want:        counts{"flows where a propagator of the function moves": 1}},
		"a number moves there": {rows: []model.Sanitizer{mark("a.F", flow)},
			propagators: propagator(model.Propagator{Flows: []model.Flow{{From: "arg0", To: "arg1"}}, NumericFlows: []model.Flow{flow}}),
			want:        counts{"flows where a propagator of the function moves": 1}},
		"beside pure": {rows: []model.Sanitizer{mark("a.F", flow)}, propagators: propagator(model.Propagator{Pure: true}),
			want: counts{"beside pure": 1}},
		"two sanitizers write there": {rows: []model.Sanitizer{mark("a.F", flow), mark("a.F", model.Flow{From: "arg1", To: "result0"})},
			want: counts{"flows where another sanitizer of the function moves": 2}},
		// a model file of Rust reads recv as arg0, and a row without flows moves recv
		"rust without flows": {language: "rust", rows: []model.Sanitizer{mark("a::f")}, want: counts{"recv": 1}},
	} {
		t.Run(name, func(t *testing.T) {
			language := c.language
			if language == "" {
				language = "go"
			}
			// a row that can be said stands beside, so that the file is not empty
			rs := madeSanitizers(language, append(c.rows, mark("a.Kept", flow))...)
			rs.Propagators = c.propagators
			for i := range rs.Propagators {
				rs.Propagators[i].Provenance = model.Provenance{Origin: model.OriginBuiltin}
			}
			all, _ := convertAndRead(t, []*model.RuleSet{rs})
			if !reflect.DeepEqual(all[0].left, c.want) {
				t.Errorf("not converted: got %v, want %v", all[0].left, c.want)
			}
		})
	}
}

// The Go functions that have a bundled sanitizer, each with what a handler calls to hand its value on.
var sanitizedCalls = map[string]string{
	"htmlEscape":     `html.EscapeString(v)`,
	"htmlString":     `htmltemplate.HTMLEscapeString(v)`,
	"htmlEscaper":    `htmltemplate.HTMLEscaper(v)`,
	"htmlJSString":   `htmltemplate.JSEscapeString(v)`,
	"textString":     `texttemplate.HTMLEscapeString(v)`,
	"textEscaper":    `texttemplate.HTMLEscaper(v)`,
	"textJSString":   `texttemplate.JSEscapeString(v)`,
	"marshal":        `marshal(v)`,
	"marshalIndent":  `indent(v)`,
	"plainFunction":  `encode(v)`,
	"plainMethod":    `text(v).Clean()`,
	"besideMoves":    `both(v, nil)`,
	"movedPastCheck": `moved(v)`,
	"unchecked":      `v`,
}

func sanitizedProgram() string {
	var handlers strings.Builder
	names := make([]string, 0, len(sanitizedCalls))
	for name := range sanitizedCalls {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		for _, sink := range []struct{ suffix, call string }{{"Response", "io.WriteString(w, %s)"}, {"Path", "os.Open(%s)"}} {
			fmt.Fprintf(&handlers, "func %s%s(w http.ResponseWriter, r *http.Request) {\n\tv := r.FormValue(\"q\")\n\t"+sink.call+"\n}\n\n",
				name, sink.suffix, sanitizedCalls[name])
		}
	}
	return `package main

import (
	"encoding/json"
	"html"
	htmltemplate "html/template"
	"io"
	"net/http"
	"os"
	texttemplate "text/template"
)

func marshal(v string) string { data, _ := json.Marshal(v); return string(data) }
func indent(v string) string { data, _ := json.MarshalIndent(v, "", " "); return string(data) }

// the rows of the test stand for these
func encode(v string) string { return v }

type text string

func (t text) Clean() string { return string(t) }

func both(v string, to *string) string { return v }

func moved(v string) string { var out string; both("", &out); return v + out }

func indentPrefix(w http.ResponseWriter, r *http.Request) {
	data, _ := json.MarshalIndent("", r.FormValue("q"), " ")
	io.WriteString(w, string(data))
}

` + handlers.String() + "func main() {}\n"
}

// A value that passed a converted sanitizer makes the findings that it makes now, with the same ids and notes: no rule
// hides it, as none hides the value that passed none. The one difference is the caveat on the prefix of MarshalIndent.
func TestConvertedSanitizersAnswerTheSame(t *testing.T) {
	prog, code := loaded(t, sanitizedProgram())
	embedded, _, _ := readBack(t)
	// the two bundled rows without flows are of Dart: the same rows, of a Go function and of a method
	var plain []model.Sanitizer
	for _, rs := range embedded {
		for _, s := range rs.Sanitizers {
			if len(s.Flows) == 0 {
				plain = append(plain, s)
			}
		}
	}
	if len(plain) != 2 {
		t.Fatalf("%d bundled rows without flows, want 2", len(plain))
	}
	plain[0].Symbol, plain[1].Symbol = "example.com/app.encode", "(example.com/app.text).Clean"
	made := madeSanitizers("go", append(plain, mark("example.com/app.both", model.Flow{From: "arg0", To: "result"}))...)
	made.Propagators = []model.Propagator{{Provenance: model.Provenance{Origin: model.OriginBuiltin}, Symbol: "example.com/app.both",
		Flows: []model.Flow{{From: "arg0", To: "arg1"}}}}

	sets := append(slices.Clone(embedded), made)
	all, read := convertAndRead(t, sets)
	var rest []*model.RuleSet
	for i, c := range all {
		left := unconverted(sets[i], c.done)
		if len(left.Sanitizers) > 0 {
			t.Fatalf("%s: sanitizers not converted: %+v", c.name, left.Sanitizers)
		}
		rest = append(rest, left)
	}
	before, beforeNotes := analyzed(t, prog, code, sets)
	after, afterNotes := analyzed(t, prog, code, slices.Concat(read, rest))

	const prefix = `"func":"example.com/app.indentPrefix"`
	others := func(lines []string) []string {
		return slices.DeleteFunc(slices.Clone(lines), func(l string) bool { return strings.Contains(l, "indentPrefix") })
	}
	compareLines(t, "finding", others(before), others(after))
	noted := func(findings []string) (n int) {
		for _, f := range findings {
			if strings.Contains(f, prefix) && strings.Contains(f, "context_dependent_sanitizer") {
				n++
			}
		}
		return n
	}
	if noted(before) != 0 || noted(after) != 1 {
		t.Errorf("caveats on the prefix: %d now and %d after, want 0 and 1", noted(before), noted(after))
	}
	if got, want := ids(t, after), ids(t, before); !slices.Equal(got, want) {
		t.Errorf("finding ids: got %v, want %v", got, want)
	}
	compareLines(t, "uncertainty", others(beforeNotes), others(afterNotes))
	// every value reaches both sinks, the checked ones as the unchecked one
	for name := range sanitizedCalls {
		for _, suffix := range []string{"Response", "Path"} {
			fn := `"func":"example.com/app.` + name + suffix + `"`
			if !slices.ContainsFunc(after, func(f string) bool { return strings.Contains(f, fn) }) {
				t.Errorf("no finding in %s%s", name, suffix)
			}
		}
	}
	// and the rows are what the checked ones are told by
	for _, symbol := range []string{"html.EscapeString", "encoding/json.MarshalIndent", "example.com/app.encode", "(example.com/app.text).Clean", "example.com/app.both"} {
		if !slices.ContainsFunc(after, func(f string) bool { return strings.Contains(f, "sanitized by "+symbol+`"`) }) {
			t.Errorf("no path through %s", symbol)
		}
	}
}
