package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// fmt calls no method for %T and %p (the type and the address), but calls Format for every other verb.
func TestGraphCallsFmtTypeAndPointerVerbsCallNothing(t *testing.T) {
	t.Parallel()
	src := `package main

import "fmt"

type F struct{}

func (F) Format(fmt.State, rune) {}

func main() {
	fmt.Sprintf("%T", F{})
	fmt.Sprintf("%p", &F{})
	fmt.Sprintf("%T %p %%", F{}, &F{})
	fmt.Sprintf("%d", F{})
	fmt.Sprintf("%T %d", F{}, F{})
}
`
	got := implicitCalls(t, src)
	f := "(example.com/c.F).Format"
	for _, c := range []struct {
		text    string
		callees []string
	}{
		{`"%T", F{}`, nil},
		{`"%p", &F{}`, nil},
		{`"%T %p %%"`, nil},
		{`"%d", F{}`, []string{f}},
		{`"%T %d"`, []string{f}},
	} {
		r := got[implicitLineOf(t, src, c.text)]
		if strings.Join(r.Callees, ",") != strings.Join(c.callees, ",") || len(r.Unresolved) != 0 {
			t.Errorf("%s: callees %v, unresolved %v; want callees %v", c.text, r.Callees, r.Unresolved, c.callees)
		}
	}
}

// A function value that is an instance of a generic function, or a thunk of a method expression, is given to a function of the
// library: the edge goes to the ID that a direct call of it would give (the instance, the thunk), which is a function of the graph with a
// body that calls the generic function or the method.
func TestGraphCallsSyntheticFuncValueImplicit(t *testing.T) {
	t.Parallel()
	src := `package main

import (
	"cmp"
	"slices"
)

type T struct{}

func (T) Cmp(T) int { return 0 }

func gen[E any](a, b E) int { return 0 }

func main() {
	s := []int{3, 1}
	slices.SortFunc(s, cmp.Compare[int])
	slices.SortFunc(s, gen[int])
	slices.SortFunc([]T{}, T.Cmp)
}
`
	got := implicitCalls(t, src)
	for _, c := range []struct {
		text    string
		callees []string
	}{
		{"cmp.Compare[int])", []string{"cmp.Compare[int]"}},
		{"gen[int])", []string{"example.com/c.gen[int]"}},
		{"T.Cmp)", []string{"(example.com/c.T).Cmp$thunk"}},
	} {
		r := got[implicitLineOf(t, src, c.text)]
		if strings.Join(r.Callees, ",") != strings.Join(c.callees, ",") || len(r.Unresolved) != 0 {
			t.Errorf("%s: callees %v, unresolved %v; want callees %v", c.text, r.Callees, r.Unresolved, c.callees)
		}
	}
}

// A range over a function value that is a parameter has no candidate for the iterator: the call of it says that it may call functions
// that are not named.
func TestGraphCallsRangeOverParamFuncIsUnresolved(t *testing.T) {
	t.Parallel()
	src := `package main

func each(seq func(yield func(int) bool)) {
	for range seq {
	}
}

func main() { each(nil) }
`
	got := implicitCalls(t, src)
	if r := got[0]; len(r.Unresolved) == 0 {
		t.Errorf("the range over a parameter has no mark: %+v (all %+v)", r, got)
	}
}

// A path through an implicit edge (the function of the library that the call names calls the next one in its own code) is "uncertain",
// not "certain": the call does not write the callee. "callers" and "callees" say the edge has kind "implicit".
func TestGraphPathThroughImplicitEdgeIsUncertain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.23\n")
	write(t, filepath.Join(dir, "fixture.go"), `package main

import "sort"

func cb(i, j int) bool { return i < j }

func main() {
	sort.Slice([]int{1}, cb)
}
`)
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-graph", db, "./...")
	out := string(runIn(t, binary, dir, nil, "graph", "path", "-graph", db, "--from", "example.com/c.main", "--to", "example.com/c.cb"))
	var res struct {
		Certainty string `json:"certainty"`
		Paths     []struct {
			Certainty string `json:"certainty"`
			Steps     []struct {
				Kind string `json:"kind"`
			} `json:"steps"`
		} `json:"paths"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if res.Certainty != "uncertain" || len(res.Paths) == 0 || res.Paths[0].Certainty != "uncertain" {
		t.Fatalf("certainty = %q, want uncertain: %s", res.Certainty, out)
	}
	found := false
	for _, s := range res.Paths[0].Steps {
		found = found || s.Kind == "implicit"
	}
	if !found {
		t.Errorf("no step of kind implicit: %s", out)
	}
}
