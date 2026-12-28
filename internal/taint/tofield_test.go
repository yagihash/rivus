package taint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A flow into a field (`to: result0.URL`) writes the field and nothing beside it, also where the result is a pointer, is
// stored somewhere first, or comes back from a function that is summarized.
func TestFlowIntoAField(t *testing.T) {
	data, err := os.ReadFile(testutil.Testdata() + "/cases/tofield/tofield.go")
	if err != nil {
		t.Fatal(err)
	}
	const rows = `model: a/b
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- function: zz.Make
  moves: [{from: arg1, to: result0.F}]
- function: zz.MakePtr
  moves: [{from: arg1, to: result.F}]
- function: zz.Nested
  moves: [{from: arg1, to: result0.In.G}]
- function: zz.NestedPtr
  moves: [{from: arg1, to: result0.In.G}]
- function: zz.ThroughP
  moves: [{from: arg1, to: result0.P.G}]
- function: zz.Pointed
  moves: [{from: arg1, to: result0.S}]
- function: zz.Two
  moves: [{from: arg1, to: result1.F}]
- function: zz.Any
  moves: [{from: arg1, to: result0.F}]
- function: zz.FillF
  moves: [{from: arg1, to: arg2.F}]
- function: (*zz.Client).Set
  moves: [{from: arg1, to: recv.Addr}]
- function: zz.FillPP
  moves: [{from: arg1, to: arg2.F}]
- function: zz.FillAny
  moves: [{from: arg1, to: arg2.F}]
- function: zz.RetPP
  moves: [{from: arg1, to: result.F}]
- function: zz.FillS
  moves: [{from: arg1, to: arg2.F}]
- function: zz.FillV
  moves: [{from: arg1, to: arg2.F}]
- function: zz.List
  moves: [{from: arg1, to: result.Items.G}, {from: arg1, to: result.ByName.G}]
- function: zz.FillList
  moves: [{from: arg1, to: arg2.F}]
- function: zz.FillIface
  moves: [{from: arg1, to: arg2.F}]
- function: zz.RetList
  moves: [{from: arg1, to: result.F}]
- function: zz.Move
  moves: [{from: arg0.F, to: result0.F}]
- function: zz.OutRes
  used_as: [{label: sql.statement, at: arg0}]
- function: zz.OutPtr
  used_as: [{label: sql.statement, at: arg0}]
- function: zz.OutLeaf
  used_as: [{label: sql.statement, at: arg0}]
`
	got := wholeSourceRun(t, map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": string(data)}, rows, ".")
	var want []string
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(line, "func want"); ok {
			name, _, _ := strings.Cut(rest, "(")
			want = append(want, "want"+name)
		}
	}
	slices.Sort(want)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("missing %q\nextra %q", diffStrings(want, got), diffStrings(got, want))
	}
}

// A function without a body that is given to a call has the row of its own model: its result is a value of its own, which
// the call that runs it does not have.
func TestFlowIntoAFieldOfAFunctionGivenToACall(t *testing.T) {
	const code = `package main

type Res struct{ F, G string }

func Get() string                    { return "" }
func Out(s string)                   {}
func Make(v string) Res
func Each(f func(string) Res, v string) {}
func Keep(f func(string) Res, v string) Res { return Res{} }

func nothingKept() { Each(Make, Get()) }
func wantKept()    { Out(Keep(Make, Get()).F) }
// the types of the result of the function given are not there: written whole
func wantKeptWhole() { Out(Keep(Make, Get()).G) }

func main() {}
`
	const rows = `model: a/b
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- function: zz.Make
  moves: [{from: arg0, to: result.F}]
- function: zz.Each
  moves: none
  calls: [{function_at: arg0, params: 1, with: [arg1]}]
- function: zz.Keep
  moves: none
  calls: [{function_at: arg0, params: 1, with: [arg1], return_to: result}]
`
	got := wholeSourceRun(t, map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": code}, rows, ".")
	if want := []string{"wantKept", "wantKeptWhole"}; !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}

// A variadic call is given variables: each is told by its own type, and the slice that holds them says nothing.
func TestFlowIntoAFieldOfAVariadicArgument(t *testing.T) {
	const code = `package main

type Res struct{ F, G string }

func Get() string              { return "" }
func Out(s string)             {}
func Scan(v string, r ...any)  {}

func wantScanned() {
	var r Res
	Scan(Get(), &r)
	Out(r.F)
}
func noScanned() {
	var r Res
	Scan(Get(), &r)
	Out(r.G)
}

func main() {}
`
	const rows = `model: a/b
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- function: zz.Scan
  moves: [{from: arg0, to: arg1.F}]
`
	got := wholeSourceRun(t, map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": code}, rows, ".")
	if want := []string{"wantScanned"}; !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}
