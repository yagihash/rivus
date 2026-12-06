package callgraph_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
)

// A call through an interface whose value comes from a standard library function that is not read (errors.Unwrap) has no type
// that VTA could see. It must still have the candidates of the class hierarchy, not none (G9).
func TestInterfaceValueFromLibraryKeepsCHACandidates(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/stdret\n\ngo 1.22\n",
		"a.go": `package stdret

import (
	"errors"
	"fmt"
)

type E struct{ n int }

func (e E) Error() string { return "e" }

func F() string {
	w := fmt.Errorf("wrap: %w", E{1})
	u := errors.Unwrap(w)
	return u.Error()
}
`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := goir.Load(dir, []string{"./..."}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := goir.Extract(p, goir.Options{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, fn := range prog.Funcs {
		if string(fn.ID) != "example.com/stdret.F" {
			continue
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Symbol != "(error).Error" {
					continue
				}
				found = true
				has := false
				for _, c := range in.Callee.Candidates {
					if c == "(example.com/stdret.E).Error" {
						has = true
					}
				}
				if !has {
					t.Errorf("u.Error() has candidates %v, want E.Error among them", in.Callee.Candidates)
				}
			}
		}
	}
	if !found {
		t.Fatal("the call u.Error() was not found in the IR")
	}
}
