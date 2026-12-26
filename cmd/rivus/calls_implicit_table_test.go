package main

import (
	"strings"
	"testing"
)

// The functions that call a function they are given are the rows of calls of the built-in model
// (internal/model/builtin/models/go-callbacks.yaml): the call graph reads which argument is called from the same
// rows that `rivus analyze` reads. A function of the rows has an implicit edge to the function it is given, a
// method of them as well (the receiver is not counted by the row), and one that has no row has none.
func TestGraphCallsModelRowsImplicit(t *testing.T) {
	t.Parallel()
	src := `package main

import (
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
)

func name(s string) string { return s }

func main() {
	var once sync.Once
	once.Do(func() {})
	_ = os.Expand("x", name)
	_ = regexp.MustCompile("x").ReplaceAllStringFunc("x", name)
	_ = slices.DeleteFunc([]int{1}, func(v int) bool { return v > 0 })
	_ = maps.EqualFunc(map[int]int{}, map[int]int{}, func(a, b int) bool { return a == b })
	_ = strings.TrimRightFunc("x", func(r rune) bool { return r == 'x' })
}
`
	got := implicitCalls(t, src)
	for _, c := range []struct {
		text    string
		callees []string
	}{
		{"once.Do(", []string{"example.com/c.main$1"}},
		{"os.Expand(", []string{"example.com/c.name"}},
		{"ReplaceAllStringFunc(", []string{"example.com/c.name"}},
		{"slices.DeleteFunc(", []string{"example.com/c.main$2"}},
		{"maps.EqualFunc(", []string{"example.com/c.main$3"}},
		{"strings.TrimRightFunc(", []string{"example.com/c.main$4"}},
	} {
		r := got[implicitLineOf(t, src, c.text)]
		if strings.Join(r.Callees, ",") != strings.Join(c.callees, ",") || len(r.Unresolved) > 0 {
			t.Errorf("%s: callees %v, unresolved %v; want callees %v", c.text, r.Callees, r.Unresolved, c.callees)
		}
	}
}
