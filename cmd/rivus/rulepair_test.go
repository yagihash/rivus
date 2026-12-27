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
func pairFlags(dir, model string) []string {
	rules := rulesOf(model)
	path := rules
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	return []string{"-rules", rules}
}
