package builtin_test

import (
	"go/importer"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"
)

// The rows of go-callbacks.yaml that say `params` say what the signatures of the standard library say (go/types),
// and the twelve functions whose callbacks the advice of CallWarnings knows all say it.
func TestCallbackParamsKnown(t *testing.T) {
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	imp := importer.ForCompiler(token.NewFileSet(), "source", nil)
	seen := map[string]bool{}
	for _, rs := range sets {
		for _, p := range rs.Propagators {
			for _, c := range p.Calls {
				if c.Params == nil {
					continue
				}
				key := p.Symbol + "/" + c.Fn
				seen[key] = true
				var sig *types.Signature
				if strings.HasPrefix(p.Symbol, "(*") {
					pkgName, rest, _ := strings.Cut(strings.TrimPrefix(p.Symbol, "(*"), ".")
					typ, method, _ := strings.Cut(rest, ").")
					pkg, err := imp.Import(pkgName)
					if err != nil {
						t.Fatal(err)
					}
					named := pkg.Scope().Lookup(typ).Type()
					obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(named), true, pkg, method)
					sig = obj.(*types.Func).Type().(*types.Signature)
				} else {
					pkgName, name, _ := strings.Cut(p.Symbol, ".")
					pkg, err := imp.Import(pkgName)
					if err != nil {
						t.Fatal(err)
					}
					sig = pkg.Scope().Lookup(name).Type().(*types.Signature)
				}
				idx := int(c.Fn[len(c.Fn)-1] - '0')
				param := sig.Params().At(idx).Type().Underlying()
				// a function taken as `any` (runtime.SetFinalizer) has no signature to hold the row to
				if i, ok := param.(*types.Interface); ok && i.Empty() {
					continue
				}
				cb, ok := param.(*types.Signature)
				if !ok {
					t.Errorf("%s: parameter %d is not a function", key, idx)
					continue
				}
				if cb.Params().Len() != *c.Params {
					t.Errorf("%s: the callback has %d parameters, params says %d", key, cb.Params().Len(), *c.Params)
				}
			}
		}
	}
	// a model that says params for no row at all would pass the loop above without looking at anything
	if len(seen) == 0 {
		t.Error("no row of the model says params: the callbacks were not read")
	}
}

// Dropping `params` from a row switches its warning off without failing anything else (the rows are held to what
// they do by the zoo and curated tests, which never read `params`), so each row of the Go standard library that says
// which arguments the callback gets (`with`) must also say how many parameters the callback has.
func TestGoCallbackRowsWithWithSayParams(t *testing.T) {
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	rows := 0
	for _, rs := range sets {
		for _, p := range rs.Propagators {
			if strings.ContainsAny(p.Symbol, ":#") {
				continue // Dart
			}
			for i, c := range p.Calls {
				if c.Fn == "" || len(c.With) == 0 {
					continue
				}
				rows++
				if c.Params == nil {
					t.Errorf("%s calls[%d]: says with but not params", p.Symbol, i)
				}
			}
		}
	}
	if rows == 0 {
		t.Error("no Go row says with: the rows were not read")
	}
}
