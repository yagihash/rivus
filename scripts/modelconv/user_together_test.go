package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/modelfile"
)

// Two rule files that are converted one at a time are read together as the two files of the current format are.
func TestUserFilesTogetherMeanTheSame(t *testing.T) {
	b := newBench(t)
	tests := map[string]struct{ first, second string }{
		"sinks of one category of rivus": {
			`ruleset: t
sinks:
  - {symbol: example.com/a.Run, category: command_injection, args: [0]}
`,
			`ruleset: t
sinks:
  - {symbol: example.com/b.Run, category: command_injection, args: [0]}
`,
		},
		"sources of one label of the user's own": {
			`ruleset: t
sources:
  - {kind: call_result, symbol: example.com/a.Load, labels: [stored]}
`,
			`ruleset: t
sources:
  - {kind: call_result, symbol: example.com/b.Load, labels: [stored]}
`,
		},
		"a source, and sinks": {
			`ruleset: t
sources:
  - {kind: call_result, symbol: example.com/a.Load, labels: [stored]}
`,
			`ruleset: t
sinks:
  - {symbol: example.com/b.Run, category: stored, args: [0]}
  - {symbol: example.com/b.Query, category: sql_injection, args: [0]}
`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			first, second := b.convert(t, "a/made.yaml", tt.first), b.convert(t, "b/made.yaml", tt.second)
			if byHand := append(slices.Clone(first.byHand), second.byHand...); len(byHand) > 0 {
				t.Fatalf("by hand: %v", byHand)
			}
			b.same(t, name, first, second)
		})
	}
}

// Each file declares the rule of its own category, and a rule is declared once. The load says where the second one is,
// to be changed to an `extend:` by hand.
func TestUserFilesOfOneOwnCategoryAreRefusedTogether(t *testing.T) {
	b := newBench(t)
	first := b.convert(t, "a.yaml", `ruleset: t
sinks:
  - {symbol: example.com/a.Run, category: test, args: [0]}
`)
	second := b.convert(t, "b.yaml", `ruleset: t
sinks:
  - {symbol: example.com/b.Run, category: test, args: [0]}
`)
	_, err := modelfile.Load(slices.Concat(b.files, first.files, second.files))
	var errs modelfile.Errors
	if !errors.As(err, &errs) || len(errs) != 1 {
		t.Fatalf("want one error, got %v", err)
	}
	if e := errs[0]; e.Code != modelfile.CodeDuplicateRule || e.File != "b.rules.yaml" || e.Line != 2 {
		t.Errorf("got %v, want %s at b.rules.yaml:2", e, modelfile.CodeDuplicateRule)
	}
}
