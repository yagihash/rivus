// Package testutil holds helpers shared by the tests.
package testutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/packs"
)

// Testdata returns the absolute path of testdata/go.
func Testdata() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "go")
}

// Load loads packages of the test module.
func Load(t testing.TB, patterns ...string) *gossa.Program {
	t.Helper()
	p, err := gossa.Load(Testdata(), patterns, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", p.LoadErrors)
	}
	return p
}

// Rules returns the test rules (testdata/go) merged with the built-in rules.
func Rules(t testing.TB) *model.Rules {
	t.Helper()
	// every shipped pack: the cases of testdata/go use the libraries of the packs (the stub of grpc), with no go.mod to read here
	all, err := packs.Load()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range all {
		names = append(names, p.File())
	}
	return Layered(t, names, filepath.Join(Testdata(), "rules.yaml"), filepath.Join(Testdata(), "rules.rules.yaml"))
}

// Layered is the built-in rules, the shipped packs of those file names and the model and rule files at paths, layered as
// the CLI layers them.
func Layered(t testing.TB, packFiles []string, paths ...string) *model.Rules {
	t.Helper()
	var files []modelfile.File
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, modelfile.File{Name: filepath.Base(p), Data: data})
	}
	y, err := builtin.Layer(files, modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	sets, err := y.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range packFiles {
		rs, err := y.RuleSet(name)
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	for _, f := range files {
		rs, err := y.UserRuleSet(f.Name)
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	rules := model.Merge(sets...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	return rules
}
