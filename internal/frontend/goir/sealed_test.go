package goir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
)

// A struct given to a function whose body is not converted (a dependency under own-packages-only) is not sealed: what that
// function writes is not seen. One given to nothing is.
func TestAStructGivenToABodyThatIsNotConvertedIsNotSealed(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod": "module zz\n\ngo 1.27\n",
		"app/app.go": `package app

import "zz/dep"

type Given struct{ On bool }
type Made struct{ On bool }
type Kept struct{ On bool }
type Called struct{ On bool }
type Declared struct{ On bool }
type Exposed struct{ On bool }
type Hidden struct{ On bool }

type Handler interface{ Handle(*Declared) }

type Argument struct{ On bool }

// methods with a type parameter of their own, whose types grow without end
type Option[T any] struct{ v T }

func (o Option[T]) Map[U any](f func(T) U) Option[U] { return Option[U]{v: f(o.v)} }
func (o Option[T]) As[U any]() *Option[U]             { return nil }

type Svc struct{}

func (Svc) Do(*Exposed) {}
func (Svc) do(*Hidden)  {}

func Run() {
	var g Given
	dep.Fill(&g)
	_ = dep.Make[Made]()
	_ = Kept{}
	dep.Each(func(*Called) {})
	var h Handler
	dep.Each(h)
	dep.Each(Svc{})
	dep.Each(Option[Argument]{})
}
`,
		"dep/dep.go": `package dep

import "encoding/json"

func Fill[T any](v *T) { _ = json.Unmarshal(nil, v) }

func Each[F any](f F) {}

func Make[T any]() *T {
	v := new(T)
	_ = json.Unmarshal(nil, v)
	return v
}
`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"./app"}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := Extract(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	sealed := map[string]bool{}
	for _, ti := range prog.Types {
		sealed[string(ti.ID)] = ti.Writes == ir.WritesSealed
	}
	for name, want := range map[string]bool{"zz/app.Given": false, "zz/app.Made": false, "zz/app.Kept": true, "zz/app.Called": false,
		"zz/app.Declared": false, "zz/app.Exposed": false, "zz/app.Hidden": true,
		"zz/app.Argument": false} {
		got, ok := sealed[name]
		if !ok || got != want {
			t.Errorf("%s: sealed = %v (listed: %v), want %v", name, got, ok, want)
		}
	}
}
