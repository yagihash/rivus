package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// sinksOfRules are the functions of the sinks of the findings of the module in dir under the rule file, one entry for
// each finding.
func sinksOfRules(t *testing.T, dir, rules string) []string {
	t.Helper()
	writeTree(t, dir, map[string]string{"r.yaml": rules})
	cmd := exec.Command(binary, "analyze", "-no-project-rules", "-rules", "r.yaml", "./...")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	var rep report.Report
	if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var out []string
	for _, f := range rep.Findings {
		out = append(out, f.Sink.Func)
	}
	slices.Sort(out)
	return out
}

const genericImplsRules = `model: test/generic-impls
language: go
entries:
- function: example.com/g/lib.Src
  value_from: [{label: http.request, at: result}]
- function: example.com/g/lib.Sink
  used_as: [{label: sql.statement, at: arg0}]
`

func implementationsRow(method, moves string) string {
	return "- function: (example.com/g/lib." + method + "\n  match: implementations\n  moves: " + moves + "\n"
}

// A row of match: implementations reaches the methods of generic types, whether the call is direct or through the
// interface, and the methods of a type that has no instance that implements the interface are not reached.
func TestImplementationsRowOfGenericTypes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod": "module example.com/g\n\ngo 1.27\n",
		"lib/lib.go": `package lib

func Src() string  { return "" }
func Sink(string)  {}
func opaque() string { return "x" }

// An interface without type parameters, and types without and with them.
type I interface{ Get(s string) string }

type Plain struct{}

func (Plain) Get(string) string { return opaque() }

type PlainP struct{}

func (*PlainP) Get(string) string { return opaque() }

type Box[T any] struct{ v T }

func (Box[T]) Get(string) string { return opaque() }

type PBox[T any] struct{ v T }

func (*PBox[T]) Get(string) string { return opaque() }

type Outer struct{ Box[int] }

// A generic interface, and types without and with type parameters.
type GI[X any] interface{ Load(x X) X }

type Str struct{}

func (Str) Load(string) string { return opaque() }

type StrP struct{}

func (*StrP) Load(string) string { return opaque() }

type GBox[T any] struct{}

func (GBox[T]) Load(T) T { var z T; return z }

type GPBox[T any] struct{}

func (*GPBox[T]) Load(T) T { var z T; return z }

// Only some instances implement these: the signature has the type parameter.
type J interface{ Put(s string) string }

type Cell[T ~string] struct{}

func (Cell[T]) Put(s T) T { return s }

type K interface{ Keep(s string) string }

type Only[T ~string] struct{}

func (Only[T]) Keep(T) T { return "x" }

// Has one instance that implements, and only it is used.
type One[T ~string] struct{}

func (One[T]) Keep2(T) T { return "x" }

type L interface{ Keep2(s string) string }
`,
		"main.go": `package main

import . "example.com/g/lib"

type name string

func plain()       { Sink(Plain{}.Get(Src())) }
func plainP()      { Sink((&PlainP{}).Get(Src())) }
func box()         { Sink(Box[int]{}.Get(Src())) }
func boxI()        { var i I = Box[int]{}; Sink(i.Get(Src())) }
func pbox()        { Sink((&PBox[int]{}).Get(Src())) }
func pboxI()       { var i I = &PBox[int]{}; Sink(i.Get(Src())) }
func promoted()    { Sink(Outer{}.Get(Src())) }
func str()         { Sink(Str{}.Load(Src())) }
func strP()        { Sink((&StrP{}).Load(Src())) }
func gbox()        { Sink(GBox[string]{}.Load(Src())) }
func gboxI()       { var i GI[string] = GBox[string]{}; Sink(i.Load(Src())) }
func gpbox()       { Sink((&GPBox[string]{}).Load(Src())) }
func gpboxI()      { var i GI[string] = &GPBox[string]{}; Sink(i.Load(Src())) }
func cell()        { Sink(Cell[string]{}.Put(Src())) }
func cellI()       { var j J = Cell[string]{}; Sink(j.Put(Src())) }
func cellNamed()   { Sink(string(Cell[name]{}.Put(name(Src())))) }
func only()        { Sink(string(Only[name]{}.Keep(name(Src())))) }
func one()         { Sink(One[string]{}.Keep2(Src())) }

func main() {
	plain(); plainP(); box(); boxI(); pbox(); pboxI(); promoted()
	str(); strP(); gbox(); gboxI(); gpbox(); gpboxI()
	cell(); cellI(); cellNamed(); only(); one()
}
`,
	})
	const through = "[{from: arg0, to: result}]"
	rows := genericImplsRules + implementationsRow("I).Get", through) + implementationsRow("GI).Load", through) +
		implementationsRow("J).Put", through) + implementationsRow("K).Keep", through) + implementationsRow("L).Keep2", through)
	got := sinksOfRules(t, dir, rows)
	// one finding for each call: none twice. only is not here (no instance of Only implements K); cellNamed is, by
	// its own body and by the row of the instance Cell[string], which names the declared method.
	var want []string
	for _, f := range []string{"box", "boxI", "cell", "cellI", "cellNamed", "gbox", "gboxI", "gpbox", "gpboxI", "one",
		"pbox", "pboxI", "plain", "plainP", "promoted", "str", "strP"} {
		want = append(want, "example.com/g."+f)
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings = %q\nwant %q", got, want)
	}

	// The row names the declared method, so it says the same of every instance, as a row written without the type
	// arguments does, and of Cell[name], which implements nothing. The body stays read in a direct call: moves: none
	// takes no flow of it away, and a check hides what it gives.
	mixed := []string{"example.com/g.cell", "example.com/g.cellI", "example.com/g.cellNamed"}
	for _, c := range []struct {
		name, rows string
		want       []string
	}{
		{"no row", "", mixed},
		{"moves: none", implementationsRow("J).Put", "none"), mixed},
		{"a check", implementationsRow("J).Put", through) +
			"  adds_check: [{label: checked.for_every_rule, at: result}]\n", nil},
	} {
		got := slices.DeleteFunc(sinksOfRules(t, dir, genericImplsRules+c.rows), func(f string) bool { return !slices.Contains(mixed, f) })
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: findings of the calls of Cell.Put = %q, want %q", c.name, got, c.want)
		}
	}
}

// A method of a generic interface that a struct embeds is named with the type arguments, as the call of it is.
func TestImplementationsRowOfEmbeddedGenericInterface(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod": "module example.com/g\n\ngo 1.27\n",
		"lib/lib.go": `package lib

func Sink(string) {}

type GI[X any] interface{ Load(x X) X }

type J interface{ Load(s string) string }

type Emb struct{ GI[string] }
`,
		"main.go": `package main

import . "example.com/g/lib"

func emb(e Emb) { Sink(e.Load("")) }

func main() { emb(Emb{}) }
`,
	})
	got := sinksOfRules(t, dir, `model: test/embedded-generic
language: go
entries:
- function: example.com/g/lib.Sink
  used_as: [{label: sql.statement, at: arg0}]
- function: (example.com/g/lib.J).Load
  match: implementations
  value_from: [{label: http.request, at: result}]
`)
	if want := []string{"example.com/g.emb"}; !slices.Equal(got, want) {
		t.Errorf("findings = %q, want %q", got, want)
	}
}
