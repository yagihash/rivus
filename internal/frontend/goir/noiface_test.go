package goir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// A struct type is marked where no interface value can be in it or below it, and the named types of its fields are listed.
func TestNoInterfaceTypes(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod": "module zz\n\ngo 1.27\n",
		"a.go": `package zz

import "unsafe"

type Tree struct {
	kids   Kids
	name   string
	handle func(any) any
	byName map[string]*Tree
}
type Kids []*Tree
type Direct struct{ v any }
type Deep struct{ t *Tree; m map[string][]chan *Direct }
type Key struct{ m map[any]int }
type Raw struct{ p unsafe.Pointer }

// generic types that hold themselves, in every way the compiler takes: the walk over them ends
type List[T any] struct{ next *List[T]; v T }
type Swap[A, B any] struct{ n *Swap[B, A]; a A }
type Node[T any] struct{ kids map[string]*Node[T]; c chan Node[*int] }
type Generic struct{ l List[int]; s Swap[int, string]; k Node[string] }

func F(t *Tree, d Deep, k Key, r Raw, g Generic) {}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"."}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := Extract(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, ti := range prog.Types {
		got[string(ti.ID)] = ti.NoInterface
	}
	for name, want := range map[string]bool{"zz.Tree": true, "zz.Direct": false, "zz.Deep": false, "zz.Key": false, "zz.Raw": false, "zz.Generic": true} {
		if v, ok := got[name]; !ok || v != want {
			t.Errorf("NoInterface of %s = %v (listed %v), want %v", name, v, ok, want)
		}
	}
	for _, n := range prog.NamedTypes {
		if n.Name == "zz.Kids" && n.Target == "[]*zz.Tree" {
			return
		}
	}
	t.Errorf("zz.Kids is not among the named types: %v", prog.NamedTypes)
}
