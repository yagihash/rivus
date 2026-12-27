package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
)

// Every language whose rules are a model file has the rule file that goes with it, and rivus reads the two that are
// written. Without the rule file the sinks of the category bench are no sinks.
func TestWriteRulesPassesTheRuleFileOfAModelFile(t *testing.T) {
	for name, l := range map[string]Lang{
		"go": goLang(), "go combos": goComboLang(dirRet), "go programs": goProgLang(), "go xmod": goXmodLang(),
		"dart": dartLang(), "dart combos": dartComboLang(""), "dart programs": dartProgLang(""), "dart xmod": dartXmodLang(""),
		"rust": rustLang(), "rust combos": rustComboLang(""), "rust programs": rustProgLang(""), "rust xmod": rustXmodLang(""), "rust std": rustStdLang(""),
	} {
		rules, err := l.Rules("", "f")
		if err != nil {
			t.Fatal(err)
		}
		flags, err := writeRules(l, filepath.Join(t.TempDir(), "f.rules.yaml"), rules)
		if err != nil {
			t.Fatal(err)
		}
		if len(flags) != 4 || flags[0] != "-rules" || flags[2] != "-rules" || flags[1] == flags[3] {
			t.Fatalf("%s: flags %v", name, flags)
		}
		var files []modelfile.File
		for _, path := range []string{flags[1], flags[3]} {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, modelfile.File{Name: filepath.Base(path), Data: data})
		}
		if !bytes.HasPrefix(files[1].Data, []byte("rules:")) {
			t.Errorf("%s: the second file is not a rule file", name)
		}
		layering, err := builtin.Layer(files, modelfile.Options{})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		set, err := layering.UserRuleSet(files[0].Name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var categories []string
		for _, s := range set.Sinks {
			categories = append(categories, s.Category)
		}
		if !slices.Contains(categories, "bench") {
			t.Errorf("%s: no sink of bench: %v", name, categories)
		}
	}
}

// The xss pass of std rewrites the model file only: its sinks and sources become those of the bundled xss rule, and the
// rule file beside it still loads.
func TestXssOfAModelFileKeepsItLoadable(t *testing.T) {
	l := dartLang()
	layering, err := builtin.Layer([]modelfile.File{
		{Name: "xss.rules.yaml", Data: []byte(xssOf.Replace(dartRules))},
		{Name: "pair.rules.yaml", Data: []byte(l.RuleFile)},
	}, modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	set, err := layering.UserRuleSet("xss.rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var sinks []string
	for _, s := range set.Sinks {
		sinks = append(sinks, s.Category)
	}
	if !slices.Contains(sinks, "xss") || slices.Contains(sinks, "bench") {
		t.Errorf("sinks of %v, want those of xss and none of bench", sinks)
	}
}
