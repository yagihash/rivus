package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// leftOut is one line for each function of a list: its name, whether it has a model row and the sinks its body had.
func leftOut(fs []report.ReplacedFunction) []string {
	var out []string
	for _, f := range fs {
		out = append(out, fmt.Sprintf("%s %v %d", f.Func, f.HasModel, f.Sinks))
	}
	return out
}

// The summary says what was left out of the project's own code, counting functions of the source: the pointer wrapper of
// Do and the instance of generic are not counted twice, and neither is the sink in the closure of generic.
func TestReplacedBodiesCountsWhatWasLeftOutOfTheProject(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), rowBodiesGo)
	rules := rowBodiesModel + rowBodiesReplaced
	full := rowBodiesSummary(t, dir, rules)
	want := []string{
		"(example.com/rb.impl).Do true 1",
		"example.com/rb.generic$1 false 1",
		"example.com/rb.handle$2 true 1",
		"example.com/rb.inside true 1",
		"(*example.com/rb.Box).Set true 0",
		"example.com/rb.each true 0",
		"example.com/rb.generic true 0",
		"example.com/rb.ident true 0",
	}
	if got := leftOut(full.All); !slices.Equal(got, want) || !slices.Equal(leftOut(full.Top), want) {
		t.Errorf("all %q\ntop %q\nwant %q", got, leftOut(full.Top), want)
	}
	if full.Project != 8 || full.WithModel != 7 || full.WithoutModel != 1 || full.Sinks != 4 || full.ReachedOnlyFromReplaced != 1 {
		t.Errorf("counts: %+v", full)
	}
	short := rowBodiesSummary(t, dir, rules, "-detail", "summary")
	if short.All != nil || !slices.Equal(leftOut(short.Top), want) || short.Project != full.Project || short.Sinks != full.Sinks {
		t.Errorf("-detail summary: %+v", short)
	}
}

// The row of a closure in a method of a generic type is written with the type arguments of the receiver, which the list
// leaves off the name: the function still has a model row.
func TestReplacedBodiesFindsTheRowOfAClosureInAGenericMethod(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), `package main

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { func() { b.v = v }() }

func main() {
	var b Box[int]
	b.Set(1)
}
`)
	sum := rowBodiesSummary(t, dir, `model: test/rowbodies
language: go
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: (*example.com/rb.Box[int]).Set$1
  moves: none
bodies:
  reason: the row stands for the body
  replaced_by_rows: [{function: "(*example.com/rb.Box[int]).Set$1"}]
`)
	if want := []string{"(*example.com/rb.Box).Set$1 true 0"}; !slices.Equal(leftOut(sum.All), want) || sum.WithModel != 1 || sum.WithoutModel != 0 {
		t.Errorf("left out: %q, %+v", leftOut(sum.All), sum)
	}
}

// The list in the summary has the ten with the most sinks; the whole list has all of them.
func TestReplacedBodiesListsTheTopTen(t *testing.T) {
	t.Parallel()
	var fs []report.ReplacedFunction
	for i := range 12 {
		fs = append(fs, report.ReplacedFunction{Func: fmt.Sprintf("f%02d", i), Sinks: i / 2})
	}
	var r report.ReplacedBodies
	r.SetProject(fs)
	if len(r.Top) != 10 || len(r.All) != 12 || r.Top[0].Func != "f10" || r.Top[1].Func != "f11" || r.Top[9].Func != "f03" || r.Sinks != 30 {
		t.Errorf("%+v", r)
	}
}

func rowBodiesSummary(t *testing.T, dir, model string, args ...string) *report.ReplacedBodies {
	t.Helper()
	out := runIn(t, binary, dir, nil, slices.Concat([]string{"analyze"}, modelAndRules(t, model, rowBodiesRules), args, []string{"./..."})...)
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if rep.Summary.ReplacedBodies == nil {
		t.Fatalf("no replaced_bodies: %s", out)
	}
	return rep.Summary.ReplacedBodies
}

// A method of a generic type keeps the type parameters in its symbol and not in the name cut from its ID: it is a method
// of the source all the same, whether a row or a type leaves it out, and what only a left out function reaches
// is counted when it is such a method.
func TestReplacedBodiesCountsTheMethodsOfAGenericType(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/gm\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import "os"

type Box[T any] struct{ v T }

func (*Box[T]) Set(p string) { os.Remove(p) }
func (Box[T]) Val(p string)  { os.Remove(p) }

type Other[T any] struct{}

func (*Other[T]) helper() {}

func left(o *Other[int]) { o.helper() }

func main() {
	p := os.Getenv("P")
	b := &Box[int]{}
	b.Set(p)
	b.Val(p)
	left(&Other[int]{})
}
`)
	want := []string{"(*example.com/gm.Box[T]).Set", "(example.com/gm.Box[T]).Val"}
	for name, rules := range map[string]string{
		"rows": `model: test/rowbodies
language: go
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: (*example.com/gm.Box[T]).Set
  moves: none
- function: (example.com/gm.Box[T]).Val
  moves: none
bodies:
  reason: the rows stand for the bodies
  replaced_by_rows:
  - {function: "(*example.com/gm.Box[T]).Set"}
  - {function: "(example.com/gm.Box[T]).Val"}
`,
		"type": `model: test/rowbodies
language: go
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries: []
bodies:
  reason: r
  replaced_by_rows: [{type: example.com/gm.Box}]
`,
	} {
		sum := rowBodiesSummary(t, dir, rules)
		var got []string
		for _, f := range sum.All {
			got = append(got, f.Func)
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) || sum.Project != 2 || sum.Sinks != 2 {
			t.Errorf("%s: left out %q, want %q: %+v", name, got, want, sum)
		}
	}
	sum := rowBodiesSummary(t, dir, `model: test/rowbodies
language: go
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: example.com/gm.left
  moves: none
bodies:
  reason: the row stands for the body
  replaced_by_rows: [{function: example.com/gm.left}]
`)
	if sum.ReachedOnlyFromReplaced != 1 {
		t.Errorf("reached only from left out: %+v", sum)
	}
}

// What the declarations of types and of packages take out of the project is counted as what a row takes:
// the closure in Do goes with it, read_anyway names Keep, which stays, and no row means no list of rows.
func TestReplacedBodiesCountsTheDeclarationsOfTheProject(t *testing.T) {
	t.Parallel()
	dir := typeBodiesProject(t)
	rep, _, _ := typeBodies(t, dir, typeBodiesGenTree+typeBodiesModel+typeBodiesKept+`  default: replaced_by_rows
  packages: [example.com/tb/gen/...]
  replaced_by_rows: [{type: example.com/tb.Client}]
`)
	sum := rep.Summary.ReplacedBodies
	if sum == nil {
		t.Fatal("no replaced_bodies")
	}
	want := []string{
		"(*example.com/tb.Client).Do false 1",
		"(example.com/tb.Client).Val false 1",
		"example.com/tb/gen.Do false 1",
		"example.com/tb/gen/sub.Do false 1",
		"(*example.com/tb.Client).Do$1 false 1",
		"(*example.com/tb.Client).Sink false 0",
	}
	slices.Sort(want)
	got := leftOut(sum.All)
	slices.Sort(got)
	if !slices.Equal(got, want) || sum.Project != 6 || sum.WithoutModel != 6 || sum.Sinks != 5 || sum.Functions != 0 {
		t.Errorf("left out %q\nwant %q\n%+v", got, want, sum)
	}
}

// A sink rule whose only calls are in a body that was left out is told apart from one that meets nothing.
func TestRulesMetOnlyInReplacedBodiesAreToldApart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import "os"

func clean(p string) { os.Remove(p) }

func main() { clean(os.Args[1]) }
`)
	rules := writeTemp(t, `model: test/rowbodies
language: go
entries:
- function: example.com/rb.clean
  moves: none
- function: os.Remove
  moves: none
  used_as: [{at: arg0, label: file.path}]
- function: os.Truncate
  moves: none
  used_as: [{at: arg0, label: file.path}]
bodies:
  reason: the row stands for the body
  replaced_by_rows: [{function: example.com/rb.clean}]
`)
	cmd := exec.Command(binary, "analyze", "-rules", rules, "./...")
	cmd.Dir = dir
	var errs strings.Builder
	cmd.Stderr = &errs
	out, err := cmd.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("%v\n%s", err, errs.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range rep.Summary.UnmatchedRules {
		got = append(got, fmt.Sprintf("%s %v", u.Symbol, u.OnlyInReplacedBodies))
	}
	if want := []string{"os.Remove true", "os.Truncate false"}; !slices.Equal(got, want) {
		t.Errorf("unmatched_rules %q, want %q", got, want)
	}
	for _, line := range []string{"1 row(s) of your model or rule files met nothing in the program", "1 row(s) of your model or rule files had something to meet only in the bodies that were left out"} {
		if !strings.Contains(errs.String(), line) {
			t.Errorf("stderr has no %q:\n%s", line, errs.String())
		}
	}
}
