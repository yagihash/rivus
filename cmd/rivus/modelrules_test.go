package main

import (
	"os"
	"path/filepath"
	"testing"
)

// modelAndRules writes a model file and a rule file in a directory of their own and returns the -rules flags that
// name both.
func modelAndRules(t *testing.T, model, rules string) []string {
	t.Helper()
	dir := t.TempDir()
	m, r := filepath.Join(dir, "model.yaml"), filepath.Join(dir, "rules.yaml")
	for p, text := range map[string]string{m: model, r: rules} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return []string{"-rules", m, "-rules", r}
}
