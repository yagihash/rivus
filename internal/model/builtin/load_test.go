package builtin_test

import (
	"go/types"
	"regexp"
	"strings"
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

var goSymbolRe = regexp.MustCompile(`^(?:\((\*?)([^)]+)\)\.([A-Za-z0-9_]+)|([^.()]+(?:/[^.()]+)*)\.([A-Za-z0-9_]+))$`)

// goSymbol splits the symbol of a row of a function or a method into its package, its receiver's type ("" for a function)
// and its name. ok is false for any other symbol.
func goSymbol(symbol string) (pkg, typ, name string, ok bool) {
	m := goSymbolRe.FindStringSubmatch(symbol)
	switch {
	case m == nil || strings.ContainsAny(symbol, ":#"):
		return "", "", "", false
	case m[2] == "":
		return m[4], "", m[5], true
	}
	i := strings.LastIndex(m[2], ".")
	if i < 0 {
		return "", "", "", false
	}
	return m[2][:i], m[2][i+1:], m[3], true
}

// lookupFunc is the function, or the method of the type typ, of that name in the package, and nil where there is none.
func lookupFunc(pkg *types.Package, typ, name string) *types.Func {
	if typ == "" {
		fn, _ := pkg.Scope().Lookup(name).(*types.Func)
		return fn
	}
	tn, ok := pkg.Scope().Lookup(typ).(*types.TypeName)
	if !ok {
		return nil
	}
	start := tn.Type()
	if !types.IsInterface(start) {
		start = types.NewPointer(start)
	}
	f, _, _ := types.LookupFieldOrMethod(start, true, pkg, name)
	fn, _ := f.(*types.Func)
	return fn
}
