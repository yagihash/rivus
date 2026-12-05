package main

import (
	_ "embed"
	"path"
	"path/filepath"
)

//go:embed rules.go.yaml.tmpl
var goRulesTmpl string

func init() { RegisterLang(goLang()) }

func goLang() Lang {
	return Lang{
		Name:  "go",
		Title: "Go",
		Rules: func(_, fixture string) (string, error) {
			return render("rules", goRulesTmpl, struct{ Package string }{path.Join(modulePath, "fixtures/go", fixture)})
		},
		Args: func(bench, fixture string) []string {
			return []string{"-C", filepath.Join(bench, "fixtures", "go", fixture)}
		},
		Source: func(bench, fixture string) (*Source, error) {
			return LoadSource(filepath.Join(bench, "fixtures", "go", fixture))
		},
		Check: func(string) error { return nil },
	}
}
