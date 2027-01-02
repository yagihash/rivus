package goir

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// A type under internal/ is the module's only when no importable package gives a way to a value of it.
func TestModuleOnly(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod": "module ex.com/m\n\ngo 1.27\n",
		"internal/p/p.go": `package p

type Aliased struct{ A int }
type Result struct{ A int }
type Param struct{ A int }
type Var struct{ A int }
type Method struct{ A int }
type Field struct{ In *Nested }
type Nested struct{ A int }
type Hidden struct{ A int }
type Private struct{ A int }
type Own struct{ A int }
type Of struct{ A int }
type Generic struct{ A int }
type Constraint struct{ A int }
type Argument struct{ A int }
type OfFunc struct{ A int }
type OfType struct{ A int }

func F() Own { return Own{} }
`,
		// (no function: nothing of this package is converted)
		"alias/alias.go": "package alias\n\nimport \"ex.com/m/internal/p\"\n\ntype A = p.Aliased\n",
		"api/api.go": `package api

import "ex.com/m/internal/p"

var V []*p.Var

func R() *p.Result { return nil }
func P(f func(*p.Param)) {}

type T struct {
	p.Field
	hidden *p.Hidden
}

func (T) M() map[string]p.Method { return nil }

type G struct{}

func (G) M[X any]() *p.Generic { return nil }

func C[X *p.Constraint]() X { return nil }

type Box[X any] struct{ V X }

// (the instances of Next have no end)
func (Box[X]) Next[Y any]() Box[[]X] { return Box[[]X]{} }

var B Box[*p.Argument]

// the type parameter is named by nothing
func Do[X interface{ Set(*p.OfFunc) }]() {}

type Unused[X interface{ Set(*p.OfType) }] struct{}

func private() p.Private { return p.Private{} }
`,
		"cmd/x/main.go": "package main\n\nimport \"ex.com/m/internal/p\"\n\nvar Out p.Of\n\nfunc main() {}\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"./..."}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := Extract(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, info := range prog.Types {
		if name, ok := strings.CutPrefix(string(info.ID), "ex.com/m/internal/p."); ok && info.ModuleOnly {
			got = append(got, name)
		}
	}
	slices.Sort(got)
	if want := []string{"Hidden", "Of", "Own", "Private"}; !slices.Equal(got, want) {
		t.Errorf("module only: %v, want %v", got, want)
	}
}
