package goir

import (
	"encoding/json"
	"go/types"
	"testing"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/testutil"
)

// exactCallee asks prog.MethodValue for a method, which makes the wrapper there and then when the program has none (the
// wrapper of a method promoted through an embedded field, or of a pointer receiver): the program gets a function while the
// table of the lifted calls is being made. The result of the extraction must not depend on whether the wrappers were
// there: the program is loaded twice, the second time with every wrapper of every method set asked for first, and the
// two extractions are the same.
func TestExtractionDoesNotDependOnWrappersMadeLate(t *testing.T) {
	t.Parallel()
	extractJSON := func(warm bool) string {
		p, err := Load(testutil.Testdata(), []string{"./cases/..."}, gossa.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.LoadErrors) != 0 {
			t.Fatalf("load errors: %v", p.LoadErrors)
		}
		if warm {
			for _, pkg := range p.SSA.AllPackages() {
				for _, m := range pkg.Members {
					tn, ok := m.(*ssa.Type)
					if !ok {
						continue
					}
					for _, typ := range []types.Type{tn.Type(), types.NewPointer(tn.Type())} {
						ms := p.SSA.MethodSets.MethodSet(typ)
						for i := 0; i < ms.Len(); i++ {
							if f := p.SSA.MethodValue(ms.At(i)); f != nil {
								_ = f
							}
						}
					}
				}
			}
		}
		out, err := Extract(p, Options{})
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(out.Funcs)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cold, warm := extractJSON(false), extractJSON(true)
	if cold != warm {
		t.Errorf("the extraction differs when the wrappers of the method sets were made first (%d bytes against %d)", len(cold), len(warm))
	}
}
