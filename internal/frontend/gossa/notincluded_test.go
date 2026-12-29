package gossa

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/goenv"
	"github.com/yagihash/rivus/internal/ir"
)

// The modules below a directory that `./...` does not reach: each case adds files to a module "mm" with a package in a/
// and a module "mm/sub" in sub/.
func TestModulesNotIncluded(t *testing.T) {
	sub := ir.ModuleNotIncluded{Dir: "sub", Module: "mm/sub"}
	other := ir.ModuleNotIncluded{Dir: "other", Module: "mm/other"}
	withOther := map[string]string{"other/go.mod": "module mm/other\n\ngo 1.24\n", "other/c/c.go": "package c\n"}
	work := func(uses string) map[string]string {
		m := map[string]string{"go.work": "go 1.24\n\nuse (\n" + uses + ")\n"}
		for k, v := range withOther {
			m[k] = v
		}
		return m
	}
	ignored := map[string]string{}
	for _, d := range []string{"testdata", "vendor", "node_modules", "_x", ".y", "a/testdata"} {
		ignored[d+"/m/go.mod"] = "module ignored\n\ngo 1.24\n"
	}
	cases := []struct {
		name     string
		files    map[string]string
		patterns []string
		want     []ir.ModuleNotIncluded
	}{
		{name: "a go.mod below the module", want: []ir.ModuleNotIncluded{sub}},
		{name: "a go.work that uses every module", files: map[string]string{"go.work": "go 1.24\n\nuse (\n.\n./sub\n)\n"}},
		{name: "a go.work that uses one of two", files: work(".\n./sub\n"), want: []ir.ModuleNotIncluded{other}},
		{name: "directories that patterns do not enter", files: ignored, want: []ir.ModuleNotIncluded{sub}},
		{name: "a module below a module below", files: map[string]string{"sub/in/go.mod": "module mm/sub/in\n"},
			want: []ir.ModuleNotIncluded{sub, {Dir: "sub/in", Module: "mm/sub/in"}}},
		{name: "one package", files: withOther, patterns: []string{"./a"}},
		{name: "a tree without modules", files: withOther, patterns: []string{"./a/..."}},
		{name: "a tree that holds one", files: withOther, patterns: []string{"./sub/..."}, want: []ir.ModuleNotIncluded{sub}},
		{name: "a wildcard inside a name", files: withOther, patterns: []string{"./s..."}, want: []ir.ModuleNotIncluded{sub}},
		{name: "an import path without modules below", files: withOther, patterns: []string{"mm/a"}},
		{name: "the import paths of the module", files: withOther, patterns: []string{"mm/..."}, want: []ir.ModuleNotIncluded{other, sub}},
		{name: "a go.mod with no module line", files: map[string]string{"sub/go.mod": "go 1.24\n"}, want: []ir.ModuleNotIncluded{{Dir: "sub"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("GOWORK", "")
			dir := t.TempDir()
			files := map[string]string{
				"go.mod": "module mm\n\ngo 1.24\n", "a/a.go": "package a\n",
				"sub/go.mod": "module mm/sub\n\ngo 1.24\n", "sub/b/b.go": "package b\n",
			}
			for k, v := range c.files {
				files[k] = v
			}
			writeModuleFiles(t, dir, files)
			got, err := ModulesNotIncluded(context.Background(), dir, c.patterns, goenv.Env{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// A module that the load has a package of was asked for, however the go command came to it.
func TestModuleOfATargetIsIncluded(t *testing.T) {
	t.Setenv("GOWORK", "")
	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{"go.mod": "module mm\n\ngo 1.24\n", "sub/go.mod": "module mm/sub\n\ngo 1.24\n"})
	targets := []*packages.Package{{Module: &packages.Module{Dir: filepath.Join(dir, "sub")}}}
	got, err := ModulesNotIncluded(context.Background(), dir, nil, goenv.Env{}, targets)
	if err != nil || got != nil {
		t.Errorf("got %+v, %v; want none", got, err)
	}
}

func writeModuleFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
