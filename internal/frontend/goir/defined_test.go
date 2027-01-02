package goir

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
)

// A type that is no struct is listed with what its values are, so that a walk down a declared type does not stop at its
// name.
func TestDefinedTypesSayWhatTheyAre(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":     "module zz\n\ngo 1.27\n\nrequire dep v0.0.0\n\nreplace dep => ./dep\n",
		"dep/go.mod": "module dep\n\ngo 1.27\n",
		"dep/dep.go": "package dep\n\ntype Names []string\n\nfunc Use(n Names) int { return len(n) }\n",
		"main.go": `package main

import (
	"dep"
	"os"
)

type node struct{ kids children }

type (
	children []*node
	kind     uint8
	label    string
	table    map[label]children
	ptr      *table
	ptrs     []ptr
	row      [4]kind
	events   chan<- kind
	hook     func(kind) label
	shape    interface{ Area() int }
	again    children
	rec      []rec
	self     *self
	list[T any] []T
	ints     list[int]
	alias    = table
	empty    struct{}
)

type holder struct {
	l list[int]
}

func main() {
	var h holder
	var a alias
	var m os.FileMode
	var r rec
	var s self
	println(dep.Use(nil), len(h.l), len(a), m, len(r), s, len(ints(nil)), len(again(nil)))
}
`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"."}, gossa.Options{Deps: true})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := Extract(p, Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	var stream bytes.Buffer
	if err := ir.Write(&stream, prog); err != nil {
		t.Fatal(err)
	}
	read, err := ir.Read(&stream)
	if err != nil {
		t.Fatal(err)
	}
	// what is not in the stream (the packages none of whose functions was converted) is asked of the program itself
	read.LibraryTypes, read.LibraryDefinedTypes = prog.LibraryTypes, prog.LibraryDefinedTypes
	canon := read.CanonType()
	for from, decls := range map[string]ir.Declarations{"extracted": prog.Declarations(), "read from the stream": read.Declarations()} {
		for id, want := range map[string]ir.TypeID{
			"zz.children": "[]*zz.node",
			"zz.kind":     "uint8",
			"zz.label":    "string",
			"zz.table":    "map[zz.label]zz.children",
			"zz.ptr":      "*zz.table",
			"zz.ptrs":     "[]zz.ptr",
			"zz.row":      "[4]zz.kind",
			"zz.events":   "chan<- zz.kind",
			"zz.hook":     "func(zz.kind) zz.label",
			"zz.shape":    "interface{Area() int}",
			"zz.again":    "[]*zz.node",
			"zz.rec":      "[]zz.rec",
			"zz.self":     "*zz.self",
			"zz.ints":     "[]int",
			"zz.alias":    "map[zz.label]zz.children",
			"dep.Names":   "[]string",
			"os.FileMode": "uint32", // an alias of io/fs.FileMode
		} {
			got, ok := decls.Underlying(canon.Canon(id))
			if !ok || got != want {
				t.Errorf("%s: %s is %q (listed: %v), want %q", from, id, got, ok, want)
			}
			if _, d := decls.Field(canon.Canon(id), "kids"); d != ir.DeclUntold {
				t.Errorf("%s: %s, which is no struct, answers for a field: %v", from, id, d)
			}
		}
		// a struct (with fields or none), a generic type, an instance of one and a type that is not there are not told
		for _, id := range []string{"zz.node", "zz.empty", "zz.list", "zz.list[int]", "zz.absent"} {
			if got, ok := decls.Underlying(id); ok {
				t.Errorf("%s: %s is told to be %q", from, id, got)
			}
		}
		if typ, d := decls.Field("zz.node", "kids"); d != ir.DeclYes || typ != "zz.children" {
			t.Errorf("%s: zz.node.kids is %q (%v)", from, typ, d)
		}
	}
}
