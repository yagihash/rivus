package main

import (
	"encoding/json"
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
	"boundary":                               2,
	"calls":                                  146,
	"config_reads":                           30,
	"context_dependent":                      2,
	"flows_unless_body":                      10,
	"from and to that differ":                9,
	"globals":                                2,
	"kind: field":                            39,
	"kind: param":                            2,
	"numeric_flows":                          77,
	"pack.dependencies after the first":      43,
	"read_impls":                             2,
	"reorders":                               3,
	"roles":                                  6,
	"runs":                                   52,
	"sanitizers":                             12,
	"self_first":                             5,
	"shared_fields":                          3,
	"siblings":                               1,
	"siblings_func":                          1,
	"sinks":                                  561,
	"verified_versions without checked_with": 1,
}

// readBack is every embedded rule file, its conversion, and the rule set that rivus reads from the model file made of it.
func readBack(t *testing.T) (embedded []*model.RuleSet, all []*converted, read []*model.RuleSet) {
	t.Helper()
	embedded, err := bundled()
	if err != nil {
		t.Fatal(err)
	}
	var files []modelfile.File
	for _, rs := range embedded {
		c, err := convert(rs)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, c)
		files = append(files, modelfile.File{Name: c.name, Data: c.data, Bundled: true})
	}
	set, err := modelfile.Load(files)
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
	return embedded, all, read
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

// merged is what model.Merge makes of the sets, field by field. Where a rule comes from, the order of rows and the mark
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
