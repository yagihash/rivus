package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"sort"
	"strings"
	"text/template"
)

// modulePath is the module of rivus-bench (its go.mod is at the root of the checkout).
const modulePath = "github.com/yagihash/rivus-bench"

// Lang is what differs between the languages of rivus-bench: where the fixtures and the ground truth are, the rules, how rivus is run on a fixture.
// A language is a file lang_<name>.go that calls RegisterLang in its init; nothing else of benchcmp names a language.
type Lang struct {
	Name  string // the directory of fixtures/ and truth/: "go", "dart"
	Title string // the heading of the table
	// Rules gives the model file for the fixture of the checkout at bench.
	Rules func(bench, fixture string) (string, error)
	// RuleFile is the rule file that goes with what Rules gives (writeRules passes both).
	RuleFile string
	// Args are the arguments of `rivus analyze` that are specific to the language, for the fixture.
	Args func(bench, fixture string) []string
	// Env, when not nil, gives what is added to the environment of the run of rivus on a fixture. A fixture with such an addition runs alone, not in a batch.
	Env func(fixture string) []string
	// NeedsDeps, when not nil, says whether a fixture calls a dependency that rivus must read for its rows to be measured.
	NeedsDeps func(fixture string) bool
	// Source reads the source of a fixture (call sites and callees: see Source). Nil for a language without it: only the lines are compared there.
	Source func(bench, fixture string) (*Source, error)
	// Decl, when not nil, gives the function that turns the place where rivus declares a function into the place where the ground truth declares it (they differ
	// for some forms of declaration: a range-over-func body in Go, a method with an annotation in Dart). Nil: the places are compared as they are.
	Decl func(bench, fixture string) (func(Pos) Pos, error)
	// ExpectCol, when not nil, gives the function that turns a place of the ground truth of a program into the column where rivus reports the same place
	// (0: not known, the row is compared by its line). Only for a language without Source: with it the places of rivus are turned into the ones of the truth instead.
	ExpectCol func(bench, name string) (func(Pos) int, error)
	// Bodiless, when not nil, gives the function that says whether the function with an id (as rivus names it), declared at a place, is a constructor that
	// rivus-bench lists as one without a body (the ground truth has no calls to it). Nil: none is.
	Bodiless func(bench, fixture string) (func(callee Pos, id string) bool, error)
	// Xmod, when not nil, is how the output of rivus is read for the fixtures of the context xmod and xwork (combos_xmod.go).
	Xmod *XmodSpec
	// Batch, when not nil, says what the fixtures of a measurement (kind: batchFixtures, batchAxes, batchCombos, batchPrograms, batchStdlib, batchCodegen) share in one
	// load (the root of the checkout's module and the patterns that name all of them, or, with holding, those in these directories, which are relative to the
	// root and written with "/"), so that rivus analyze -batch analyses many of them in one process
	// (batch.go). Nil: a run of rivus for each fixture. This is the one place that says which language is batched and over what.
	Batch func(bench, kind string, holding ...string) (root string, patterns []string)
	// Extractor says that the language is read by an extractor of its own (Dart, Rust), so that the drift check extracts a fixture once and the other
	// runs of rivus on it read that IR (graphcheck.RunExtractOnce). Go has none.
	Extractor bool
	// Check says whether this machine can analyse the language at all. An error is a language that was NOT run, not an empty table.
	Check func(bench string) error
	// Flags, when not nil, adds the command line flags that are specific to the language.
	Flags func(fs *flag.FlagSet)
}

var registry = map[string]Lang{}

// RegisterLang makes a language known to benchcmp. It is called from the init of the file of the language.
func RegisterLang(l Lang) {
	if _, ok := registry[l.Name]; ok {
		panic("benchcmp: language registered twice: " + l.Name)
	}
	// rivus analyze -batch loads Go packages: no language is read by an extractor and batched
	if l.Extractor && l.Batch != nil {
		panic("benchcmp: language with both an extractor and a batch: " + l.Name)
	}
	registry[l.Name] = l
}

// langNames gives the names of the registered languages, sorted.
func langNames() []string {
	var names []string
	for n := range registry {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// addLangFlags adds the flags of every language to fs.
func addLangFlags(fs *flag.FlagSet) {
	for _, n := range langNames() {
		if f := registry[n].Flags; f != nil {
			f(fs)
		}
	}
}

// parseLangs reads a comma separated list of languages; the order of the list is the order of the tables.
func parseLangs(list string) ([]Lang, error) {
	var out []Lang
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		l, ok := registry[name]
		if !ok {
			return nil, fmt.Errorf("unknown language %q (%s)", name, strings.Join(langNames(), ", "))
		}
		for _, o := range out {
			if o.Name == name {
				return nil, fmt.Errorf("language %q is listed twice", name)
			}
		}
		out = append(out, l)
	}
	return out, nil
}

func render(name, tmpl string, data any) (string, error) {
	// q writes the words as one YAML string (a double quoted one, which a JSON string is): a path with ": " or " #" in it stays one value
	t, err := template.New(name).Funcs(template.FuncMap{"q": func(s ...string) string { b, _ := json.Marshal(strings.Join(s, "")); return string(b) }}).Parse(tmpl)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		return "", err
	}
	return b.String(), nil
}
