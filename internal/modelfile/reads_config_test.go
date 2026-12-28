package modelfile

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// `reads_config` of an entry of a user's file is a fact and no part of a row: an entry that says nothing else makes no
// row, and one with other keys makes the row of those.
func TestReadsConfigOfAnEntry(t *testing.T) {
	files := userModel("entries:\n" +
		"- {function: a.F, reads_config: true, rationale: r}\n" +
		"- {function: a.G, moves: none, reads_config: true}\n" +
		"- {function: a.H, reorders: false, reads_config: true}\n")
	set, err := Load(files.files())
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, e := range set.Models[0].Entries {
		rows = append(rows, e.(*FunctionRow).Function)
	}
	if !reflect.DeepEqual(rows, []string{"a.G"}) {
		t.Errorf("rows of %q, want of a.G alone", rows)
	}
	rs, err := lower(t, files, "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	var reads []string
	for _, c := range rs.ConfigReads {
		reads = append(reads, c.Symbol)
		if c.Origin != model.OriginHuman {
			t.Errorf("%s: origin %q", c.Symbol, c.Origin)
		}
	}
	if !reflect.DeepEqual(reads, []string{"a.F", "a.G", "a.H"}) {
		t.Errorf("config reads of %q", reads)
	}
}

func TestReadsConfigOfAnEntryRefused(t *testing.T) {
	for _, c := range []struct {
		entries string
		want    Code
		says    string
	}{
		{"- {function: a.F, reads_config: false}", CodeValue, "cannot be false"},
		{"- {function: a.F, reads_config: yes please}", CodeValue, "m.yaml:4:"},
		{"- extend: a.F\n  add: {reads_config: true}", CodeUnknownField, "an entry of its own"},
		{"- extend: a.F\n  add: {moves: none, reads_config: true}", CodeUnknownField, "an entry of its own"},
		{"- function: (a.I).M\n  match: implementations\n  reads_config: true", CodeKeyConflict, "m.yaml:5:"},
		{"- function: (a.I).M\n  match: implementations\n  moves: none\n  reads_config: true", CodeKeyConflict, "m.yaml:5:"},
		{"- {function: a.F, reads_config: true}\n- {function: a.F, reads_config: true}", CodeDuplicateRow, "m.yaml:5:"},
		{"- {function: 'a.com/v*x.F', reads_config: true}", CodeValue, "/v*"},
		{"- {type: a.T, value_from: [{label: http.request, as: parameter}], reads_config: true}", CodeUnknownField, "reads_config"},
	} {
		got := loadText(t, userModel("entries:\n"+c.entries+"\n"))
		if !strings.Contains(got, string(c.want)) || !strings.Contains(got, c.says) || strings.Count(got, "E-") != 1 {
			t.Errorf("%s: got %q, want one %s that says %q", c.entries, got, c.want, c.says)
		}
	}
	// a bundled file says it in `facts`
	got := loadText(t, bundledModel("entries:\n- {function: a.F, reads_config: true}\n"))
	if !strings.Contains(got, string(CodeUserOnly)) || !strings.Contains(got, "`facts`") || strings.Count(got, "E-") != 1 {
		t.Errorf("bundled: got %q", got)
	}
}
