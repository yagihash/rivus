package main

import (
	"path/filepath"
	"testing"
)

// An interface value that a standard library function returned (errors.Unwrap(w).Error(): the library body is not read, so no type is known
// to flow into the value) is a call that reaches nothing: `rivus graph calls` says so at its place ("unresolved": "no_candidates"),
// instead of leaving the call out. G9: a call has an edge, or an uncertainty at its place; never neither.
func TestGraphCallsInterfaceValueFromLibrary(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "fixture.go"), `package main

import (
	"errors"
	"fmt"
)

type E struct{}

func (E) Error() string { return "e" }

func main() {
	w := fmt.Errorf("wrap: %w", E{})
	u := errors.Unwrap(w)
	_ = u.Error()
}
`)
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-graph", db, "./...")
	var found bool
	for _, l := range parseCalls(t, runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)) {
		if l.Kind != "interface" || l.Name != "(error).Error" || l.Site == "" {
			continue
		}
		found = true
		if l.Callee == nil && l.Unresolved != "no_candidates" {
			t.Errorf("the call at %s has neither an edge nor an unresolved mark: %+v", l.Site, l)
		}
	}
	if !found {
		t.Fatal("the call u.Error() is not in the call graph")
	}
}
