package main

import (
	_ "embed"
	"path"
	"path/filepath"
)

//go:embed rules.go.yaml.tmpl
var goRulesTmpl string

func init() { RegisterLang(goLang()) }

// goBatch is Lang.Batch of Go. Without holding it loads every package of the measurement. With it, only what is in those directories: a session holds the
// packages of the patterns <dir>/... and gives them to the runs below <dir> (gossa.Session), so each directory is one such pattern.
func goBatch(bench, kind string, holding ...string) (string, []string) {
	if len(holding) == 0 {
		return bench, []string{"./" + kind + "/go/..."}
	}
	patterns := make([]string, len(holding))
	for i, d := range holding {
		patterns[i] = "./" + d + "/..."
	}
	return bench, patterns
}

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
		Batch: goBatch,
		Check: func(string) error { return nil },
	}
}
