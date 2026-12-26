package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// A user's own source reaches the redirect of shelf, which takes it, and not the body of the same call, which xss does
// not take it for; no flow has two findings.
func TestOwnSourceLabelAtShelf(t *testing.T) {
	b := newBench(t)
	f, err := os.Open("testdata/dartcond/app.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	code, err := ir.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	// found is the categories and labels of the findings, by the sink's position
	found := func(u userConversion) map[string][]string {
		findings, _ := analyzedProgram(t, code, ir.NewStreamTexts(code), model.Merge(b.read(t, u)...), false)
		out := map[string][]string{}
		for _, line := range findings {
			var x struct {
				Category string   `json:"category"`
				Labels   []string `json:"labels"`
				Source   struct {
					Symbol string `json:"symbol"`
				} `json:"source"`
				Sink struct {
					Symbol   string `json:"symbol"`
					Position struct {
						Line int `json:"line"`
						Col  int `json:"column"`
					} `json:"position"`
				} `json:"sink"`
			}
			if err := json.Unmarshal([]byte(line), &x); err != nil {
				t.Fatal(err)
			}
			for _, l := range x.Labels {
				k := fmt.Sprintf("%d:%d %s", x.Sink.Position.Line, x.Sink.Position.Col, x.Category)
				out[k] = append(out[k], l)
				slices.Sort(out[k])
			}
		}
		return out
	}
	own := userConversion{files: []modelfile.File{{Name: "own.yaml", Data: []byte(`model: acme/app
language: dart
labels:
  value_from:
    - {name: acme/store.row, means: a row read from a store}
entries:
  - function: package:dartcond/app.dart#q
    value_from: [{label: acme/store.row, at: result0}]
`)}}}
	before, after := found(userConversion{}), found(own)
	var redirects int
	for k, labels := range after {
		var mine []string
		for _, l := range labels {
			if l == "acme/store.row" {
				mine = append(mine, l)
			}
		}
		switch {
		case strings.HasSuffix(k, " open_redirect"):
			redirects++
			if len(mine) != 1 {
				t.Errorf("%s: labels %q, want the user's once", k, labels)
			}
		case len(mine) > 0:
			t.Errorf("%s takes the user's source: %q", k, labels)
		}
	}
	if redirects != 2 {
		t.Errorf("%d redirects with findings, want 2: %v", redirects, after)
	}
	// every finding of rivus's own source is as before
	for k, labels := range before {
		for _, l := range labels {
			if !slices.Contains(after[k], l) {
				t.Errorf("%s lost %s", k, l)
			}
		}
	}
}
