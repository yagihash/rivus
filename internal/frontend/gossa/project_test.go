package gossa

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestProjectModule(t *testing.T) {
	cases := []struct {
		name string
		m    *packages.Module
		want bool
	}{
		{"nil", nil, false},
		{"main", &packages.Module{Main: true}, true},
		{"replace dir", &packages.Module{Replace: &packages.Module{Dir: "/x"}}, true},
		{"replace version", &packages.Module{Replace: &packages.Module{Version: "v1", Dir: "/x"}}, false},
		{"plain dependency", &packages.Module{}, false},
	}
	for _, c := range cases {
		if got := ProjectModule(c.m); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDepDirFilter(t *testing.T) {
	dir := t.TempDir()
	f := DepDirFilter(dir, []string{"skel"})
	if !f(filepath.Join(dir, "skel", "a")) || f(filepath.Join(dir, "other")) || f("") {
		t.Error("-dep-dir filter wrong")
	}
}
