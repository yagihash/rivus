package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// The rule set made of a model file is one the analysis runs on: a value goes from what the file says is from outside,
// through what the file says moves it, to a sink. A check that the file adds hides no rule, and a check for every rule
// hides them all.
func TestAnalysisOfAModelFile(t *testing.T) {
	const src = `package zz

func In() string { return "" }

func Pass(s string) string { return "" }

func Escape(s string) string { return "" }

func Allow(s string) string { return "" }

func Out(s string) {}

func moved() { Out(Pass(In())) }

func escaped() { Out(Escape(In())) }

func allowed() { Out(Allow(In())) }
`
	const file = `model: a/b
language: go
entries:
- function: zz.In
  value_from: [{label: http.request.body, at: result0}]
- function: zz.Pass
  moves: [{from: arg0, to: result0}]
- function: zz.Escape
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: html.escaped, at: result0}]
- function: zz.Allow
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: checked.for_every_rule, at: result0}]
`
	set, err := modelfile.Load([]modelfile.File{{Name: "m.yaml", Data: []byte(file)}})
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rs, err := layered.RuleSet(modelfile.FileID{Name: "m.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	sink, err := model.Parse(strings.NewReader("ruleset: t/sink\nsinks: [{symbol: zz.Out, args: [0], category: injection, accepts: [user_input]}]\n"), "sink.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rules := model.Merge(rs, sink)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := loadIR(t, dir, "./...")
	res := l.engine(l.sites(rules), rules, DefaultOptions()).Run()
	var got []string
	for _, f := range res.Findings {
		got = append(got, strconv.Itoa(f.Sink.Position.Line))
	}
	slices.Sort(got)
	// the sinks of moved and of escaped
	if want := []string{"13", "15"}; !slices.Equal(got, want) {
		t.Errorf("sinks of the findings at lines %v, want %v", got, want)
	}
}
