package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// notYet is what of the embedded files is not converted yet, by key. Converting more lowers it, until it is empty.
var notYet = counts{
	"body_replaced_packages":                 18,
	"config_reads":                           30,
	"from and to that differ":                9,
	"globals":                                2,
	"kind: field":                            39,
	"kind: param":                            2,
	"pack.dependencies after the first":      43,
	"read_impls":                             2,
	"roles":                                  6,
	"runs":                                   52,
	"sanitizers":                             12,
	"self_first":                             5,
	"siblings":                               1,
	"siblings_func":                          1,
	"unless_arg_entry":                       12,
	"unless_arg_value":                       2,
	"unless_header_set":                      7,
	"verified_versions without checked_with": 1,
	"when_arg_type":                          5,
}

// readBack is every embedded rule file, its conversion, and the rule set that rivus reads from the model file made of it.
func readBack(t *testing.T) (embedded []*model.RuleSet, all []*converted, read []*model.RuleSet) {
	t.Helper()
	embedded, err := bundled()
	if err != nil {
		t.Fatal(err)
	}
	all, read = convertAndRead(t, embedded)
	return embedded, all, read
}

// convertAndRead is the conversion of the sets, and what rivus reads from the model files made of them. edit changes
// the conversions before the rule file is made of them.
func convertAndRead(t *testing.T, sets []*model.RuleSet, edit ...func([]*converted)) (all []*converted, read []*model.RuleSet) {
	t.Helper()
	var files []modelfile.File
	for _, rs := range sets {
		c, err := convert(rs)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, c)
		files = append(files, modelfile.File{Name: c.name, Data: c.data, Bundled: true})
	}
	for _, e := range edit {
		e(all)
	}
	rules, err := ruleFile(all)
	if err != nil {
		t.Fatal(err)
	}
	set, err := modelfile.Load(append(files, rules))
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all {
		rs, err := layered.RuleSet(modelfile.FileID{Name: c.name, Bundled: true})
		if err != nil {
			t.Fatal(err)
		}
		// a model file of Rust counts self as arg0 whether or not the current file says self_first
		if strings.HasPrefix(c.name, "rust-") {
			c.done.SelfFirst = true
		}
		read = append(read, rs)
	}
	return all, read
}

// The embedded files and their conversion mean the same to the analysis, but for what is in notYet.
func TestConvertedMeansTheSame(t *testing.T) {
	embedded, all, got := readBack(t)
	if len(embedded) != 64 {
		t.Errorf("%d embedded files, want 64", len(embedded))
	}
	var want []*model.RuleSet
	left := counts{}
	for i, c := range all {
		left.add(c.left)
		checkRecord(t, embedded[i], c)
		// Merge does not read the library that loads a file
		if !reflect.DeepEqual(got[i].Pack, c.done.Pack) {
			t.Errorf("%s: library:\nwant %+v\n got %+v", c.name, c.done.Pack, got[i].Pack)
		}
		want = append(want, c.done)
	}
	if !reflect.DeepEqual(left, notYet) {
		t.Errorf("not converted:\n got %v\nwant %v", left, notYet)
	}
	for _, e := range provenanceDiffs(want, got) {
		t.Error(e)
	}
	w, g := merged(t, want), merged(t, got)
	for k := range w {
		if !reflect.DeepEqual(w[k], g[k]) {
			diff(t, k, w[k], g[k])
		}
	}
}

// The candidates that were looked at are kept in record_only, which nothing reads.
func checkRecord(t *testing.T, rs *model.RuleSet, c *converted) {
	t.Helper()
	var doc struct {
		Record struct {
			Rejected []model.Rejected `yaml:"rejected"`
			Deferred []model.Deferred `yaml:"deferred"`
		} `yaml:"record_only"`
	}
	if err := yaml.Unmarshal(c.data, &doc); err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(doc.Record.Rejected, rs.Rejected, func(a, b model.Rejected) bool { return reflect.DeepEqual(a, b) }) ||
		!slices.Equal(doc.Record.Deferred, rs.Deferred) {
		t.Errorf("%s: record_only differs", c.name)
	}
}

// provenances is where the rules of each function and type come from, with the sinks of a function apart.
func provenances(sets []*model.RuleSet) map[string][]model.Provenance {
	out := map[string][]model.Provenance{}
	for _, rs := range sets {
		for _, s := range rs.Sources {
			name := "function " + s.Symbol
			if s.Symbol == "" {
				name = "type " + s.Type
			}
			out[name] = append(out[name], s.Provenance)
		}
		for _, s := range rs.Sinks {
			// apart from the other rows: a bundled file of its own can say the sinks of a function, with its own origin
			out["sink "+s.Symbol] = append(out["sink "+s.Symbol], s.Provenance)
		}
		for _, s := range rs.Sanitizers {
			out["function "+s.Symbol] = append(out["function "+s.Symbol], s.Provenance)
		}
		for _, p := range rs.Propagators {
			out["function "+p.Symbol] = append(out["function "+p.Symbol], p.Provenance)
		}
	}
	return out
}

// provenanceDiffs is how where the rules come from differs between the rows that were converted and the rows that were
// read back, over all the files: a function that two bundled files say is read from one of them. origin, decided_at and
// model_version are not compared: a model file does not hold them, and what is read gets its origin from its file.
// An entry has one rationale, so that one is not compared row by row: every rationale of the rows has to be in what is
// read, and what is read has to be made of them.
func provenanceDiffs(want, got []*model.RuleSet) []string {
	var out []string
	w, g := provenances(want), provenances(got)
	for _, name := range slices.Sorted(maps.Keys(w)) {
		var whys []string
		for _, p := range w[name] {
			whys = append(whys, p.Rationale)
		}
		// the longest first, so that one that is a part of another does not cut it
		slices.SortFunc(whys, func(a, b string) int { return cmp.Or(len(b)-len(a), strings.Compare(a, b)) })
		whys = slices.Compact(whys)
		for _, why := range whys {
			if !slices.ContainsFunc(g[name], func(p model.Provenance) bool { return strings.Contains(p.Rationale, why) }) {
				out = append(out, fmt.Sprintf("%s: rationale %q is not read", name, why))
			}
		}
		if len(g[name]) == 0 {
			out = append(out, name+": not read")
		}
		for _, read := range g[name] {
			rest := read.Rationale
			for _, why := range whys {
				rest = strings.ReplaceAll(rest, why, "")
			}
			if strings.Trim(rest, "; ") != "" {
				out = append(out, fmt.Sprintf("%s: rationale %q says more than the rows: %q", name, read.Rationale, rest))
			}
			read.Rationale, read.Origin, read.DecidedAt, read.ModelVersion = "", "", "", ""
			for _, p := range w[name] {
				p.Rationale, p.Origin, p.DecidedAt, p.ModelVersion = "", "", "", ""
				if !reflect.DeepEqual(p, read) {
					out = append(out, fmt.Sprintf("%s: want %+v, got %+v", name, p, read))
				}
			}
		}
	}
	return out
}

// A row that says who wrote it, when and with which model is written without that, which the reader would refuse, and keeps
// its rationale, for every kind of row that is converted. The embedded files have no such rows, so these are made here.
func TestRationaleAloneIsCopied(t *testing.T) {
	p := model.Provenance{Origin: "llm", DecidedAt: "2000-01-02", Rationale: "reads the reply", ModelVersion: "m-1"}
	other := p
	other.Rationale = "reads" // a part of the other one, and still a rationale of its own
	operand := 0
	rs := &model.RuleSet{Name: "rivus/go/made@1", Origin: "builtin:go-made.yaml",
		Sources: []model.Source{
			{Provenance: p, Kind: model.KindCallResult, Symbol: "a.Read", Labels: []string{"user_input"}},
			{Provenance: p, Kind: model.KindCallbackParam, Symbol: "a.Each", Operand: &operand, Labels: []string{"user_input"}},
			{Provenance: p, Kind: model.KindParamType, Type: "*a.Request", Labels: []string{"user_input"}},
		},
		Propagators: []model.Propagator{
			{Provenance: other, Symbol: "a.Read", Flows: []model.Flow{{From: "arg0", To: "result"}}},
			{Provenance: model.Provenance{Origin: model.OriginBuiltin}, Symbol: "a.Lock", Pure: true},
		},
	}
	all, read := convertAndRead(t, []*model.RuleSet{rs})
	if len(all[0].left) > 0 {
		t.Fatalf("not converted: %v", all[0].left)
	}
	for _, e := range provenanceDiffs([]*model.RuleSet{rs}, read) {
		t.Error(e)
	}
	for _, got := range provenances(read)["function a.Read"] {
		if want := "reads the reply; reads"; got.Rationale != want {
			t.Errorf("rationale of a.Read: got %q, want %q", got.Rationale, want)
		}
	}
}

// A rule with what a model file cannot say of where it comes from is counted and left out, not written without it.
func TestProvenanceThatCannotBeSaid(t *testing.T) {
	generated := model.Provenance{Origin: model.OriginGenerated, Decision: model.DecisionIDs{"d"}}
	rs := &model.RuleSet{Name: "rivus/go/made@1", Origin: "builtin:go-made.yaml",
		Sources: []model.Source{
			{Provenance: generated, Kind: model.KindCallResult, Symbol: "a.Read", Labels: []string{"user_input"}},
			{Provenance: model.Provenance{Origin: "human"}, Kind: model.KindCallResult, Symbol: "a.Kept", Labels: []string{"user_input"}},
		},
		Propagators: []model.Propagator{{Provenance: generated, Symbol: "a.Copy", Flows: []model.Flow{{From: "arg0", To: "result"}}}},
	}
	all, read := convertAndRead(t, []*model.RuleSet{rs})
	if want := (counts{"decision": 2, "origin generated": 2}); !reflect.DeepEqual(all[0].left, want) {
		t.Errorf("not converted: got %v, want %v", all[0].left, want)
	}
	if got := slices.Sorted(maps.Keys(provenances(read))); !slices.Equal(got, []string{"function a.Kept"}) {
		t.Errorf("rows read: %v", got)
	}
}

// merged is what model.Merge makes of the sets, field by field. Where a rule comes from (provenanceDiffs compares it), the order of rows and the mark
// that lets a more specific rule of a model file win (model.Source.BySpecificity, which a rule file cannot write) are
// left out: the rows are sorted before they are merged.
func merged(t *testing.T, sets []*model.RuleSet) map[string]any {
	t.Helper()
	var plain []*model.RuleSet
	for _, rs := range sets {
		p := *rs
		p.DefaultOrigin = ""
		p.Sources = slices.Clone(p.Sources)
		for i := range p.Sources {
			p.Sources[i].Provenance = model.Provenance{}
			p.Sources[i].BySpecificity = false
			p.Sources[i].Labels = slices.Sorted(slices.Values(p.Sources[i].Labels))
		}
		p.Propagators = slices.Clone(p.Propagators)
		for i := range p.Propagators {
			p.Propagators[i].Provenance = model.Provenance{}
		}
		p.Sanitizers = slices.Clone(p.Sanitizers)
		for i := range p.Sanitizers {
			p.Sanitizers[i].Provenance = model.Provenance{}
		}
		p.Sinks = slices.Clone(p.Sinks)
		for i := range p.Sinks {
			p.Sinks[i].Provenance = model.Provenance{}
		}
		p.Sinks = joinedSinks(p.Sinks)
		p.Sources, p.VerifiedVersions = sorted(p.Sources), sorted(p.VerifiedVersions)
		plain = append(plain, &p)
	}
	r := model.Merge(plain...)
	r.Sets = nil
	for symbol, rows := range r.Propagators {
		r.Propagators[symbol] = joined(rows)
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// joinedSinks puts the sinks of one function and category together, as a model file says them: the places of a
// function that one rule is about. The short form of a part (field) is written as a part, and the places are sorted.
func joinedSinks(rows []model.Sink) []model.Sink {
	var out []model.Sink
	everyArg := map[int]bool{}
	for _, s := range rows {
		every := len(s.Args) == 0 && len(s.Named) == 0 && s.Field == "" && len(s.Parts) == 0 && !s.Recv && s.Varargs.Empty()
		if s.Field != "" {
			s.Parts, s.Field, s.Args, s.Named, s.Recv = s.PartList(), "", nil, nil, false
		}
		i := slices.IndexFunc(out, func(o model.Sink) bool {
			return o.Symbol == s.Symbol && o.Category == s.Category && slices.Equal(o.Accepts, s.Accepts)
		})
		if i < 0 {
			i, out = len(out), append(out, model.Sink{Symbol: s.Symbol, Category: s.Category, Accepts: s.Accepts})
		}
		o := &out[i]
		everyArg[i] = everyArg[i] || every
		o.Args = slices.Compact(sorted(append(o.Args, s.Args...)))
		o.Named = slices.Compact(sorted(append(o.Named, s.Named...)))
		o.Parts = sorted(append(o.Parts, s.Parts...))
		o.Recv = o.Recv || s.Recv
	}
	for i := range out {
		if everyArg[i] {
			out[i].Args, out[i].Named, out[i].Parts = nil, nil, nil
		}
	}
	// the order of the sinks of a function says which category names a finding only at the same places, and no bundled
	// function has two categories at one
	return sorted(out)
}

// joined puts the rows of one function together: a model file has one entry for a function, and each row passes on
// what its own flows carry, so one row with the flows of several means the same.
func joined(rows []model.Propagator) []model.Propagator {
	one := rows[0]
	one.Flows = nil
	for _, row := range rows {
		one.Flows = append(one.Flows, row.Flows...)
		one.Pure = one.Pure && row.Pure
	}
	one.Flows = slices.Compact(sorted(one.Flows))
	one.NumericFlows, one.SharedFields, one.Calls = nil, nil, nil
	for _, row := range rows {
		one.NumericFlows = append(one.NumericFlows, row.NumericFlows...)
		one.SharedFields = append(one.SharedFields, row.SharedFields...)
		one.Calls = append(one.Calls, row.Calls...)
		one.Reorders = one.Reorders || row.Reorders
		one.FlowsUnlessBody = one.FlowsUnlessBody || row.FlowsUnlessBody
		one.Boundary = cmp.Or(one.Boundary, row.Boundary)
	}
	one.NumericFlows = slices.Compact(sorted(one.NumericFlows))
	one.SharedFields = slices.Compact(sorted(one.SharedFields))
	return []model.Propagator{one}
}

func sorted[T any](in []T) []T {
	out := slices.Clone(in)
	slices.SortStableFunc(out, func(a, b T) int {
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		return slices.Compare(x, y)
	})
	return out
}

// diff names the entries of a field that differ, the first few of them.
func diff(t *testing.T, field string, want, got any) {
	t.Helper()
	w, wok := want.(map[string]any)
	g, gok := got.(map[string]any)
	if !wok || !gok {
		x, _ := json.Marshal(want)
		y, _ := json.Marshal(got)
		t.Errorf("%s:\nwant %.600s\n got %.600s", field, x, y)
		return
	}
	keys := map[string]bool{}
	for k := range w {
		keys[k] = true
	}
	for k := range g {
		keys[k] = true
	}
	n := 0
	for k := range keys {
		if !reflect.DeepEqual(w[k], g[k]) {
			if n++; n <= 4 {
				x, _ := json.Marshal(w[k])
				y, _ := json.Marshal(g[k])
				t.Errorf("%s[%s]:\nwant %.400s\n got %.400s", field, k, x, y)
			}
		}
	}
	t.Errorf("%s: %d entries differ", field, n)
}
