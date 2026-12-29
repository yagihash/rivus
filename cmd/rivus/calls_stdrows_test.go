package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/model/builtin"
)

// The rows of calls and runs that ship say which of the program's code the standard library calls. What a user's file
// makes of a row holds for the call graph too: with no file the edges are those of the shipped rows, a `cancel` takes
// both away, a row of the user's for the function replaces the calls (runs cannot be written in a user's file, so it
// stays), and an `extend` adds. -no-builtin-rules changes none of it.
func TestStdCallEdgesFollowUserRows(t *testing.T) {
	t.Parallel()
	const src = `package c

import (
	"fmt"
	"slices"
)

type T struct{}

func (T) String() string { return "" }

func byName(a, b string) int { return 0 }

func Run(s []string) string {
	slices.SortFunc(s, byName)
	return fmt.Sprint(T{})
}
`
	sortLine, printLine := implicitLineOf(t, src, "slices.SortFunc("), implicitLineOf(t, src, "fmt.Sprint(")
	cmpCall, stringCall := []string{"example.com/c.byName"}, []string{"(example.com/c.T).String"}
	row := func(body string) string { return "model: example/m\nlanguage: go\nentries:\n" + body }
	cases := []struct {
		name         string
		rules        string // "": no file
		sortd, print []string
	}{
		{"no file", "", cmpCall, stringCall},
		{"cancel of calls", row("  - cancel: slices.SortFunc\n"), nil, stringCall},
		{"cancel of runs", row("  - cancel: fmt.Sprint\n"), cmpCall, nil},
		{"row without calls", row("  - function: slices.SortFunc\n    moves: none\n"), nil, stringCall},
		// the entry is not used, so the calls of the shipped row are made
		{"row without calls for another type", row("  - function: slices.SortFunc\n    signature: func(int)\n    moves: none\n"), cmpCall, stringCall},
		{"row without calls for the type", row("  - function: slices.SortFunc\n    signature: \"func[S ~[]E, E any](S, func(E, E) int)\"\n    moves: none\n"), nil, stringCall},
		{"row with calls", row("  - function: slices.SortFunc\n    calls: [{function_at: arg1, with: [arg0, arg0]}]\n"), cmpCall, stringCall},
		{"cancel and row with calls", row("  - cancel: slices.SortFunc\n") + "  - function: slices.SortFunc\n    calls: [{function_at: arg1}]\n", cmpCall, stringCall},
		{"row for a runs function", row("  - function: fmt.Sprint\n    moves: none\n"), cmpCall, stringCall},
		{"extend of calls", row("  - extend: slices.SortFunc\n    add:\n      calls: [{function_at: arg7}]\n"), cmpCall, stringCall},
		{"extend adds calls", row("  - function: slices.SortFunc\n    moves: none\n  - extend: slices.SortFunc\n    add:\n      calls: [{function_at: arg1}]\n"), cmpCall, stringCall},
		{"extend of runs", row("  - extend: fmt.Sprint\n    add:\n      used_as: [{label: sql.statement, at: arg0}]\n"), cmpCall, stringCall},
		{"rule over a built-in label", "rules:\n  - rule: mine\n    pairs:\n      - pair: p\n        value_from: [{label: \"*\"}]\n        used_as: [{function: example.com/c.byName, at: arg0}]\n", cmpCall, stringCall},
	}
	for _, c := range cases {
		for _, flags := range [][]string{nil, {"-no-builtin-rules"}} {
			t.Run(strings.Join(append([]string{c.name}, flags...), " "), func(t *testing.T) {
				dir := t.TempDir()
				write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.23\n")
				write(t, filepath.Join(dir, "fixture.go"), src)
				args := slices.Concat([]string{"index", "-db", filepath.Join(dir, "g.db")}, flags)
				if c.rules != "" {
					write(t, filepath.Join(dir, "rules.yaml"), c.rules)
					args = append(args, "-rules", filepath.Join(dir, "rules.yaml"))
				}
				runIn(t, binary, dir, nil, append(args, "./...")...)
				got := map[int][]string{}
				out := runIn(t, binary, dir, nil, "graph", "calls", "-db", filepath.Join(dir, "g.db"))
				for _, ln := range strings.Split(strings.TrimSpace(string(out)), "\n") {
					var l implicitLine
					if err := json.Unmarshal([]byte(ln), &l); err != nil {
						t.Fatalf("%v: %s", err, ln)
					}
					var line int
					if _, err := fmtSscanSite(l.Site, &line); err == nil && l.Implicit && l.Callee != nil {
						got[line] = append(got[line], l.Callee.ID)
						sort.Strings(got[line])
					}
				}
				if !slices.Equal(got[sortLine], c.sortd) {
					t.Errorf("slices.SortFunc calls %v, want %v", got[sortLine], c.sortd)
				}
				if !slices.Equal(got[printLine], c.print) {
					t.Errorf("fmt.Sprint calls %v, want %v", got[printLine], c.print)
				}
			})
		}
	}
}

// A user's file that names no function of the table leaves the whole table as it ships.
func TestStdTableUnchangedByOtherRows(t *testing.T) {
	got, err := stdTable(builtin.All, []userFile{{path: "r.yaml", data: []byte("model: example/m\nlanguage: go\nentries:\n  - function: example.com/c.F\n    moves: none\n")}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, goir.ShippedStdTable()) {
		t.Errorf("the table changed: %v", got)
	}
}
