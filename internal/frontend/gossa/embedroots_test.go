package gossa

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/tools/go/packages"
)

// The embed roots of a package of the project are listed, all: and a directory name with glob characters included; those of a
// module of the module cache, which cannot change, are not.
func TestEmbedRoots(t *testing.T) {
	top := filepath.Join(t.TempDir(), "p[1]")
	for _, d := range []string{"main/static/sub", "cache/static", "replaced/static"} {
		if err := os.MkdirAll(filepath.Join(top, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	pkg := func(name string, m *packages.Module, patterns ...string) *packages.Package {
		p := &packages.Package{ID: name, Dir: filepath.Join(top, name), Module: m}
		for _, pat := range patterns {
			p.EmbedPatterns = append(p.EmbedPatterns, filepath.Join(p.Dir, pat))
		}
		return p
	}
	got := embedRoots([]*packages.Package{
		pkg("main", &packages.Module{Main: true}, "all:static/sub", "static"),
		pkg("cache", &packages.Module{Version: "v1.0.0", Dir: top}, "static"),
		pkg("replaced", &packages.Module{Version: "v1.0.0", Replace: &packages.Module{Dir: top}}, "static"),
	})
	want := []string{filepath.Join(top, "main/static"), filepath.Join(top, "replaced/static"), EmbedAll + filepath.Join(top, "main/static/sub")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("embedRoots = %q, want %q", got, want)
	}
}
