package goir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
)

// What an interface holds is given up only where reflection can set a field of it.
func TestWritesOfAStructHeldByAnInterface(t *testing.T) {
	got := fieldWritesOf(t, `package main

type Copied struct{ Kind int }

type ByPointer struct{ Kind int }

type Behind struct{ Kind int }
type behind struct{ in []Behind; one *Behind }

type InSlice struct{ Kind int }
type inSlice struct{ In []InSlice }

type InArray struct{ Kind int }
type inArray struct{ In [1]InArray }

type InMap struct{ Kind int }
type KeyInMap struct{ Kind int }
type behindMap struct{ m map[int]BehindMap }
type BehindMap struct{ Kind int }
type maps struct{ A map[int]InMap; B map[KeyInMap]int }

type InChan struct{ Kind int }
type chans struct{ In chan InChan }
type BehindChan struct{ Kind int }
type behindChan struct{ in chan BehindChan }

type Embedded struct{ Kind int }
type part struct{ Last Embedded }
type whole struct{ part }

type Given struct{ Kind int }
type Copy struct{ Kind int }
type given struct{ in []Given; one Copy }

func (g *given) All() []Given { return g.in }
func (g *given) One() Copy    { return g.one }

type Taken struct{ Kind int }
type taker struct{}

func (taker) Put(Taken) {}

type TakenByFunc struct{ Kind int }
type FromField struct{ Kind int }
type FromCopy struct{ Kind int }
type fields struct{ Put func(TakenByFunc); Get func() FromField }
type copied struct{ Get func() FromCopy }

type Unexported struct{ Kind int }
type unexported struct{ in []Unexported }

func (u *unexported) all() []Unexported { return u.in }

type Converted struct{ Kind int }
type converted Converted

type Never struct{ Kind int }

func main() {
	var held []any
	held = append(held, Copied{}, &ByPointer{}, &behind{}, inSlice{}, inArray{}, maps{}, behindMap{}, chans{}, behindChan{}, &whole{}, &given{}, &unexported{}, &behind{}, taker{}, &fields{}, copied{})
	_ = converted(Converted{})
	_ = Never{}
	_ = held
}
`)
	for name, want := range map[string]ir.FieldWrites{
		"Copied": ir.WritesReadOnly, "ByPointer": ir.WritesUnseen, "Behind": ir.WritesReadOnly, "InSlice": ir.WritesUnseen,
		"InArray": ir.WritesReadOnly, "InMap": ir.WritesUnseen, "KeyInMap": ir.WritesUnseen, "BehindMap": ir.WritesReadOnly,
		"InChan": ir.WritesUnseen, "BehindChan": ir.WritesReadOnly,
		"Embedded": ir.WritesUnseen, "Given": ir.WritesUnseen, "Copy": ir.WritesReadOnly, "Unexported": ir.WritesReadOnly,
		"Taken": ir.WritesUnseen, "TakenByFunc": ir.WritesUnseen, "FromField": ir.WritesUnseen, "FromCopy": ir.WritesReadOnly,
		"Converted": ir.WritesUnseen, "Never": ir.WritesSealed,
	} {
		if w, ok := got["zz."+name]; !ok || w != want {
			t.Errorf("%s: writes = %v (listed: %v), want %v", name, w, ok, want)
		}
	}
}

// Where reflection can put a value into an interface, a changed copy of what the program converts to it can go there.
func TestWritesWithAnInterfaceThatReflectionSets(t *testing.T) {
	for name, slot := range map[string]struct {
		holder       string
		plain, named ir.FieldWrites
	}{
		"a field":                    {"&struct{ A any }{}", ir.WritesUnseen, ir.WritesUnseen},
		"a pointer":                  {"new(any)", ir.WritesUnseen, ir.WritesUnseen},
		"a slice":                    {"[]any{}", ir.WritesUnseen, ir.WritesUnseen},
		"a map":                      {"map[int]any{}", ir.WritesUnseen, ir.WritesUnseen},
		"a channel":                  {"make(chan any)", ir.WritesUnseen, ir.WritesUnseen},
		"an interface with a method": {"&struct{ N Namer }{}", ir.WritesReadOnly, ir.WritesUnseen},
		"an unexported field":        {"&struct{ a any }{}", ir.WritesReadOnly, ir.WritesReadOnly},
		"a copy":                     {"struct{ A any }{}", ir.WritesReadOnly, ir.WritesReadOnly},
	} {
		t.Run(name, func(t *testing.T) {
			got := fieldWritesOf(t, `package main

type Namer interface{ Name() }

type Plain struct{ Kind int }

type Named struct{ Kind int }

func (Named) Name() {}

func main() {
	var held []any
	held = append(held, Plain{}, Named{}, `+slot.holder+`)
	_ = held
}
`)
			for name, want := range map[string]ir.FieldWrites{"Plain": slot.plain, "Named": slot.named} {
				if w, ok := got["zz."+name]; !ok || w != want {
					t.Errorf("%s: writes = %v (listed: %v), want %v", name, w, ok, want)
				}
			}
		})
	}
}

// A program that asks reflect for what writes through an unexported field gives up all that an interface holds.
func TestWritesWithReflectNewAt(t *testing.T) {
	got := fieldWritesOf(t, `package main

import (
	"reflect"
	"unsafe"
)

type Copied struct{ Kind int }
type Never struct{ Kind int }

func main() {
	var held any = Copied{}
	_ = held
	_ = Never{}
	var n int
	_ = reflect.NewAt(reflect.TypeOf(0), unsafe.Pointer(&n))
}
`)
	for name, want := range map[string]ir.FieldWrites{"Copied": ir.WritesUnseen, "Never": ir.WritesSealed} {
		if w, ok := got["zz."+name]; !ok || w != want {
			t.Errorf("%s: writes = %v (listed: %v), want %v", name, w, ok, want)
		}
	}
}

// So does one that asks reflect for an address, or takes apart with unsafe what holds an interface.
func TestWritesPastReflect(t *testing.T) {
	for name, escape := range map[string]string{
		"an interface":               `_ = (*[2]uintptr)(unsafe.Pointer(&held))`,
		"a struct with an interface": `_ = unsafe.Pointer(&struct{ n int; in [1]any }{in: [1]any{held}})`,
		"the pointer of a reflected": `_ = reflect.ValueOf(&held).Pointer()`,
		"the unsafe pointer of one":  `_ = reflect.ValueOf(&held).UnsafePointer()`,
	} {
		t.Run(name, func(t *testing.T) {
			got := fieldWritesOf(t, `package main

import (
	"reflect"
	"unsafe"
)

type Copied struct{ Kind int }
type Never struct{ Kind int }

var _ = reflect.TypeOf
var _ unsafe.Pointer

func main() {
	var held any = Copied{}
	`+escape+`
	_ = Never{}
}
`)
			for name, want := range map[string]ir.FieldWrites{"Copied": ir.WritesUnseen, "Never": ir.WritesSealed} {
				if w, ok := got["zz."+name]; !ok || w != want {
					t.Errorf("%s: writes = %v (listed: %v), want %v", name, w, ok, want)
				}
			}
		})
	}
}

// What the standard library does with unsafe inside itself does not: a program that uses atomic.Pointer takes nothing apart.
func TestWritesWithUnsafeInTheStandardLibrary(t *testing.T) {
	got := fieldWritesOf(t, `package main

import "sync/atomic"

type Copied struct{ Kind int }

func main() {
	var held any = Copied{}
	new(atomic.Pointer[any]).Store(&held)
}
`)
	if w, ok := got["zz.Copied"]; !ok || w != ir.WritesReadOnly {
		t.Errorf("Copied: writes = %v (listed: %v), want %v", w, ok, ir.WritesReadOnly)
	}
}

func fieldWritesOf(t *testing.T, src string) map[string]ir.FieldWrites {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "main.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// as the CLI loads: with the bodies of the dependencies, and so the instances of generic functions of the standard library
	p, err := Load(dir, []string{"."}, gossa.Options{Deps: true})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := Extract(p, Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]ir.FieldWrites{}
	for _, ti := range prog.Types {
		out[string(ti.ID)] = ti.Writes
	}
	return out
}
