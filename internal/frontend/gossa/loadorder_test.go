package gossa

import (
	"go/token"
	"testing"
)

// Each switch of the order of the load (Options.LoadOrder, loadOrderEnv) does change the order: the packages come in the
// reverse order, and the files are in the file set at other places. If it changed nothing, the tests that use it would
// see nothing. Not parallel: it sets the environment.
func TestLoadOrderSwitchChangesTheOrder(t *testing.T) {
	load := func(seed string) ([]string, map[string]int) {
		p, err := Load(testdata, []string{"./..."}, Options{NaiveForm: true, LoadOrder: seed})
		if err != nil {
			t.Fatal(err)
		}
		bases := map[string]int{}
		p.Fset.Iterate(func(f *token.File) bool { bases[f.Name()] = f.Base(); return true })
		return p.PkgPaths, bases
	}
	t.Setenv(loadOrderEnv, "")
	paths, bases := load("")
	changed := func(by string, paths2 []string, bases2 map[string]int) {
		t.Helper()
		if len(paths) < 2 || paths[0] != paths2[len(paths2)-1] {
			t.Fatalf("%s: the packages are not in the reverse order: %v and %v", by, paths, paths2)
		}
		moved := 0
		for n, b := range bases {
			if bases2[n] != b {
				moved++
			}
		}
		if moved == 0 {
			t.Fatalf("%s: no file went into the file set at another place", by)
		}
	}
	paths2, bases2 := load("a")
	changed("Options.LoadOrder", paths2, bases2)
	t.Setenv(loadOrderEnv, "a")
	paths2, bases2 = load("")
	changed(loadOrderEnv, paths2, bases2)
	if got := (Options{LoadOrder: "b"}).loadOrder(); got != "b" {
		t.Errorf("the seed with both set = %q, want the one of the options", got)
	}
}
