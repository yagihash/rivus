package builtin_test

import (
	"go/types"
	"testing"

	"golang.org/x/tools/go/packages"
)

// loadTypes loads the packages with the mode and returns their types by package path; the test is skipped when the go command cannot.
func loadTypes(t *testing.T, mode packages.LoadMode, paths []string) map[string]*types.Package {
	t.Helper()
	loaded, err := packages.Load(&packages.Config{Mode: mode}, paths...)
	if err != nil {
		t.Skipf("cannot load the packages: %v", err)
	}
	byPath := map[string]*types.Package{}
	for _, p := range loaded {
		if p.Types != nil {
			byPath[p.PkgPath] = p.Types
		}
	}
	return byPath
}
