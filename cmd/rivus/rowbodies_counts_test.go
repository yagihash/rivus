package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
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
	rules := "ruleset: t@1\nreplaces_bodies: true\n" + rowBodiesRows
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
	sum := rowBodiesSummary(t, dir, "ruleset: t@1\nreplaces_bodies: true\npropagators:\n  - {symbol: \"(*example.com/rb.Box[int]).Set$1\", pure: true}\n")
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

func rowBodiesSummary(t *testing.T, dir, rules string, args ...string) *report.ReplacedBodies {
	t.Helper()
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, rules)
	out := runIn(t, binary, dir, nil, append(append([]string{"analyze", "-rules", p}, args...), "./...")...)
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if rep.Summary.ReplacedBodies == nil {
		t.Fatalf("no replaced_bodies: %s", out)
	}
	return rep.Summary.ReplacedBodies
}
