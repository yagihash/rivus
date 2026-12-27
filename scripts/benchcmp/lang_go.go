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
		Name:     "go",
		Title:    "Go",
		RuleFile: benchRuleFile,
		Rules: func(_, fixture string) (string, error) {
			return render("rules", goRulesTmpl, struct{ Package string }{path.Join(modulePath, "fixtures/go", fixture)})
		},
		Args: func(bench, fixture string) []string {
			return []string{"-C", filepath.Join(bench, "fixtures", "go", fixture)}
		},
		Source: func(bench, fixture string) (*Source, error) {
			return LoadSource(filepath.Join(bench, "fixtures", "go", fixture))
		},
		Decl: func(bench, fixture string) (func(Pos) Pos, error) {
			src, err := LoadSource(filepath.Join(bench, "fixtures", "go", fixture))
			if err != nil {
				return nil, err
			}
			return src.normalizeDecl, nil
		},
		Batch: func(bench, kind string) (string, []string) { return bench, []string{"./" + kind + "/go/..."} },
		Check: func(string) error { return nil },
	}
}
