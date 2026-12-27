package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// The note "the symbol already has a sink rule" is the same for a query of the source and for query -db of a file written with the
// same rules, for a symbol that a rule makes a sink (also one that no call reaches) and for one that no rule names.
func TestQueryDBNotesMatchTheSource(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/qn\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n\nfunc source() string { return \"s\" }\nfunc sink(v string) {}\nfunc unused(v string) {}\n\nfunc main() { sink(source()) }\n")
	rules := modelAndRules(t, `model: test/query_db_notes
language: go
labels:
  value_from: [{name: test/source.t, means: a value of t}]
  used_as: [{name: test/sink.t, means: a sink of t}, {name: test/sink.u, means: a sink of u}]
entries:
- function: example.com/qn.source
  value_from: [{at: result, label: test/source.t}]
- function: example.com/qn.sink
  used_as: [{at: arg0, label: test/sink.t}]
- function: example.com/qn.unused
  used_as: [{at: arg0, label: test/sink.u}]
`, `rules:
- rule: t
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.t}]}]
- rule: u
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.u}]}]
`)
	flags := append([]string{"-no-builtin-sources-sinks", "-no-project-rules"}, rules...)
	db := filepath.Join(t.TempDir(), "g.db")
	runIn(t, binary, dir, nil, append([]string{"analyze", "-db", db, "-detail", "summary"}, append(flags, "./...")...)...)

	notes := func(out []byte) []string {
		var res struct {
			Notes []string `json:"notes"`
		}
		if err := json.Unmarshal(out, &res); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return res.Notes
	}
	for _, sym := range []string{"example.com/qn.sink", "example.com/qn.unused", "example.com/qn.other"} {
		src := notes(runIn(t, binary, dir, nil, append([]string{"query", "-sink", sym}, append(flags, "./...")...)...))
		saved := notes(runIn(t, binary, dir, nil, "query", "-db", db, "-sink", sym))
		has := func(ns []string) bool {
			for _, n := range ns {
				if strings.HasPrefix(n, "the symbol already has a sink rule") {
					return true
				}
			}
			return false
		}
		if has(src) != (sym != "example.com/qn.other") {
			t.Errorf("%s: the source query's notes: %q", sym, src)
		}
		var srcNote, dbNote string
		for _, n := range src {
			if strings.HasPrefix(n, "the symbol already has") {
				srcNote = n
			}
		}
		for _, n := range saved {
			if strings.HasPrefix(n, "the symbol already has") {
				dbNote = n
			}
		}
		if srcNote != dbNote {
			t.Errorf("%s: the note differs\nsource: %q\ndb:     %q", sym, srcNote, dbNote)
		}
	}
}
