package main

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type implicitLine struct {
	callLine
	Implicit bool `json:"implicit"`
}

// implicitCalls gives, for the call at a line of fixture.go, the callees that the call graph says the call makes in
// the code of the standard library (implicit edges: "FuncID"), and the reasons it gives for the callees it does not name.
func implicitCalls(t *testing.T, src string) map[int]struct {
	Callees    []string
	Unresolved []string
} {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.23\n")
	write(t, filepath.Join(dir, "fixture.go"), src)
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-graph", db, "./...")
	type res = struct {
		Callees    []string
		Unresolved []string
	}
	out := map[int]res{}
	for _, ln := range strings.Split(strings.TrimSpace(string(runIn(t, binary, dir, nil, "graph", "calls", "-graph", db))), "\n") {
		var l implicitLine
		if err := json.Unmarshal([]byte(ln), &l); err != nil {
			t.Fatalf("%v: %s", err, ln)
		}
		var line int
		if _, err := fmtSscanSite(l.Site, &line); err != nil {
			line = 0 // a call that has no place in the source (the call of an iterator by a range over a function)
		}
		r := out[line]
		switch {
		case l.Implicit && l.Callee != nil:
			r.Callees = append(r.Callees, l.Callee.ID)
		case l.Unresolved == "implicit_callee_unknown":
			r.Unresolved = append(r.Unresolved, l.Unresolved)
		}
		out[line] = r
	}
	for _, r := range out {
		sort.Strings(r.Callees)
	}
	return out
}

// implicitLineOf is the line of the first line of src that holds text.
func implicitLineOf(t *testing.T, src, text string) int {
	t.Helper()
	for i, l := range strings.Split(src, "\n") {
		if strings.Contains(l, text) {
			return i + 1
		}
	}
	t.Fatalf("%q is not in the source", text)
	return 0
}

func fmtSscanSite(site string, line *int) (int, error) {
	parts := strings.Split(site, ":")
	if len(parts) != 3 {
		return 0, json.Unmarshal([]byte("x"), line)
	}
	return 1, json.Unmarshal([]byte(parts[1]), line)
}

// What fmt calls on its operands (G12): the methods of the type that was made into the interface, by the rules of the verbs. A call whose
// operand is not known, or that may print a value with methods inside what it prints, says so.
func TestGraphCallsFmtImplicit(t *testing.T) {
	t.Parallel()
	src := `package main

import (
	"errors"
	"fmt"
)

type E struct{}

func (E) Error() string { return "e" }

type S struct{}

func (S) String() string { return "s" }

type F struct{}

func (F) Format(fmt.State, rune) {}
func (F) String() string         { return "f" }

type P struct{}

func (*P) String() string { return "p" }

type W struct{ s S }

type Both struct{}

func (Both) Error() string  { return "b" }
func (Both) String() string { return "b" }

func main() {
	var err error = E{}
	fmt.Println(E{})
	fmt.Sprintf("%d", E{})
	fmt.Sprintf("%v", err)
	fmt.Sprint(F{})
	fmt.Sprint(P{})
	fmt.Sprint(&P{})
	fmt.Sprint(W{})
	fmt.Sprint(Both{})
	fmt.Errorf("wrap: %w", E{})
	fmt.Sprint(42, "x", []int{1})
	fmt.Sprint(S{}, E{})
	fmt.Sprintf("%#v", S{})
	_ = errors.New
}

func param(x any, xs ...any) {
	fmt.Println(x)
	fmt.Println(xs...)
}
`
	got := implicitCalls(t, src)
	for _, c := range []struct {
		text    string
		callees []string
		unknown bool
	}{
		{"fmt.Println(E{})", []string{"(example.com/c.E).Error"}, false},
		{`"%d", E{}`, nil, false}, // %d prints a number: no method is called
		{`"%v", err`, []string{"(example.com/c.E).Error"}, false},
		{"Sprint(F{})", []string{"(example.com/c.F).Format"}, false}, // Format wins over String
		{"Sprint(P{})", nil, false},                                  // String has a pointer receiver: P{} does not have it
		{"Sprint(&P{})", []string{"(*example.com/c.P).String"}, false},
		{"Sprint(W{})", nil, true},                                        // W holds an S, and fmt prints it through its String
		{"Sprint(Both{})", []string{"(example.com/c.Both).Error"}, false}, // Error before String
		{`"wrap: %w"`, []string{"(example.com/c.E).Error"}, false},
		{`Sprint(42, "x"`, nil, false},
		{"Sprint(S{}, E{})", []string{"(example.com/c.E).Error", "(example.com/c.S).String"}, false},
		{`"%#v", S{}`, nil, false}, // S has no GoString, and %#v does not call String
		{"Println(x)", nil, true},
		{"Println(xs...)", nil, true},
	} {
		line := 0
		if c.text != "" {
			line = implicitLineOf(t, src, c.text)
		}
		r := got[line]
		if strings.Join(r.Callees, ",") != strings.Join(c.callees, ",") || (len(r.Unresolved) > 0) != c.unknown {
			t.Errorf("%s: callees %v, unresolved %v; want callees %v, unknown %v", c.text, r.Callees, r.Unresolved, c.callees, c.unknown)
		}
	}
}

// What errors.Is, errors.As and errors.Unwrap call on an error: Is, As and Unwrap of its type, and, when it has Unwrap, the chain
// goes on into what it returns, which is not known.
func TestGraphCallsErrorsImplicit(t *testing.T) {
	t.Parallel()
	src := `package main

import "errors"

type Base struct{}

func (Base) Error() string { return "base" }

type Outer struct{ inner error }

func (Outer) Error() string   { return "outer" }
func (Outer) Is(error) bool   { return false }
func (Outer) As(any) bool     { return false }
func (o Outer) Unwrap() error { return o.inner }

func main() {
	var b Base
	_ = errors.Is(Outer{Base{}}, Base{})
	_ = errors.As(Outer{Base{}}, &b)
	_ = errors.Unwrap(Outer{Base{}})
	_ = errors.Is(Base{}, Base{})
}

func param(err error) {
	_ = errors.Is(err, Base{})
}
`
	got := implicitCalls(t, src)
	for _, c := range []struct {
		text    string
		callees []string
		unknown bool
	}{
		{"errors.Is(Outer", []string{"(example.com/c.Outer).Is", "(example.com/c.Outer).Unwrap"}, true},
		{"errors.As(Outer", []string{"(example.com/c.Outer).As", "(example.com/c.Outer).Unwrap"}, true},
		{"errors.Unwrap(Outer", []string{"(example.com/c.Outer).Unwrap"}, true},
		{"errors.Is(Base{}", nil, false}, // Base has no Is and no Unwrap: nothing to call, and the chain ends
		{"errors.Is(err", nil, true},
	} {
		line := 0
		if c.text != "" {
			line = implicitLineOf(t, src, c.text)
		}
		r := got[line]
		if strings.Join(r.Callees, ",") != strings.Join(c.callees, ",") || (len(r.Unresolved) > 0) != c.unknown {
			t.Errorf("%s: callees %v, unresolved %v; want callees %v, unknown %v", c.text, r.Callees, r.Unresolved, c.callees, c.unknown)
		}
	}
}

// A function value given to a function of the standard library that the table does not name may be called by it: the call says so
// (a call graph does not leave the edge out in silence), and a function without a function value in its arguments does not.
func TestGraphCallsFuncValueToLibraryIsUnresolved(t *testing.T) {
	t.Parallel()
	src := `package main

import (
	"strings"
	"time"
)

func main() {
	time.AfterFunc(time.Second, func() {})
	_ = strings.ToUpper("x")
}
`
	got := implicitCalls(t, src)
	if r := got[implicitLineOf(t, src, "time.AfterFunc")]; len(r.Unresolved) == 0 || len(r.Callees) != 0 {
		t.Errorf("time.AfterFunc(d, func) is not marked: %+v", r)
	}
	if r := got[implicitLineOf(t, src, "strings.ToUpper")]; len(r.Unresolved) != 0 {
		t.Errorf("strings.ToUpper has a mark: %+v", r)
	}
}

// What the functions of sort, slices and strings call: the methods of sort.Interface, the function value that is given (a function literal,
// through a variable too, or a declared function). A function value that is not known (a parameter) is marked.
func TestGraphCallsSortSlicesStringsImplicit(t *testing.T) {
	t.Parallel()
	src := `package main

import (
	"slices"
	"sort"
	"strings"
)

type S []int

func (s S) Len() int           { return len(s) }
func (s S) Less(i, j int) bool { return s[i] < s[j] }
func (s S) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

func up(r rune) rune { return r }

func main() {
	s := S{3, 1, 2}
	sort.Sort(s)
	sort.IsSorted(s)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	pred := func(v int) bool { return v > 1 }
	_ = slices.IndexFunc(s, pred)
	_ = strings.Map(up, "x")
	sort.Search(3, func(i int) bool { return true })
}

func param(s []int, f func(int, int) int) {
	slices.SortFunc(s, f)
}

func iter(s []int) {
	for range slices.Values(s) {
	}
}
`
	got := implicitCalls(t, src)
	for _, c := range []struct {
		text    string
		callees []string
		unknown bool
	}{
		{"sort.Sort(s)", []string{"(example.com/c.S).Len", "(example.com/c.S).Less", "(example.com/c.S).Swap"}, false},
		{"sort.IsSorted(s)", []string{"(example.com/c.S).Len", "(example.com/c.S).Less"}, false},
		{"sort.Slice(", []string{"example.com/c.main$1"}, false},
		{"slices.IndexFunc(", []string{"example.com/c.main$2"}, false},
		{"strings.Map(", []string{"example.com/c.up"}, false},
		{"sort.Search(", []string{"example.com/c.main$3"}, false},
		{"slices.SortFunc(", nil, true},
		{"", []string{"example.com/c.iter$1"}, false}, // the call of the iterator has no place in the source
	} {
		line := 0
		if c.text != "" {
			line = implicitLineOf(t, src, c.text)
		}
		r := got[line]
		if strings.Join(r.Callees, ",") != strings.Join(c.callees, ",") || (len(r.Unresolved) > 0) != c.unknown {
			t.Errorf("%s: callees %v, unresolved %v; want callees %v, unknown %v", c.text, r.Callees, r.Unresolved, c.callees, c.unknown)
		}
	}
}
