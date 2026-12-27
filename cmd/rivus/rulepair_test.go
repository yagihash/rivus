package main

import (
	"os"
	"path/filepath"
	"strings"
)

// rulesOf is the rule file beside the model file of a fixture: X.rules.yaml for X.yaml.
func rulesOf(model string) string { return strings.TrimSuffix(model, ".yaml") + ".rules.yaml" }

// pairFlags passes the rule file beside a model file, for a helper whose fixtures do not all have one. A relative name
// is read from dir.
func pairFlags(dir, model string) []string { return fileFlags(dir, rulesOf(model)) }

// ruleFlags is pairFlags for the model file too: a fixture that adds no row of its own has none.
func ruleFlags(dir, model string) []string {
	return append(fileFlags(dir, model), pairFlags(dir, model)...)
}

// fileFlags is -rules name when the file is there. A relative name is read from dir.
func fileFlags(dir, name string) []string {
	path := name
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	return []string{"-rules", name}
}
