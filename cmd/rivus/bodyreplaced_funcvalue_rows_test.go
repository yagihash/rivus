package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// Two rows of one call whose functions given have no body.
func writeFuncValueRowsProject(t *testing.T, root string) {
	t.Helper()
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	write(t, filepath.Join(lib, "go.mod"), "module example.com/lib\n\ngo 1.21\n")
	write(t, filepath.Join(lib, "lib.go"), `package lib

func Both(a, b string, f, g func(string) string, out *string) string { return f(a) }

func Pass(s string) string { return s }

func Drop(s string) string { return "ok" }
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/lib"
)

func main() {
	http.HandleFunc("/first", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		var out string
		lib.Both(q, "x", lib.Pass, lib.Drop, &out)
		exec.Command(out).Run()
	})
	http.HandleFunc("/second", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		var out string
		lib.Both("x", q, lib.Drop, lib.Pass, &out)
		exec.Command(out).Run()
	})
}
`)
}

const fvRowsRules = `model: test/funcvaluerows
language: go
library: {module: example.com/lib}
bodies:
  default: replaced_by_rows
  packages: [example.com/lib]
  reason: the body is the model
entries:
  - function: example.com/lib.Both
    calls:
      - {function_at: arg2, with: [arg0], return_to: result}
      - {function_at: arg3, with: [arg1], return_to: arg4}
  - function: example.com/lib.Pass
    moves: [{from: arg0, to: result}]
  - function: example.com/lib.Drop
    moves: none
`

// Each row of a call has a result of its own: the first row's does not reach what the second row's goes to.
func TestBodyReplacedFunctionValueRowsAreApart(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFuncValueRowsProject(t, root)
	app := filepath.Join(root, "app")
	rules := brRules(t, app, "fvrows.yaml", fvRowsRules)
	out := runIn(t, binary, app, nil, "analyze", "-rules", rules, "./...")
	var got fvReport
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var lines []int
	for _, f := range got.Findings {
		lines = append(lines, f.Sink.Position.Line)
	}
	sort.Ints(lines)
	// /second (21): Pass is the second row, whose result goes to out; not /first (15): Drop is the second row, and the result
	// of Pass (the first row) goes to the result of Both only
	if want := []int{21}; !reflect.DeepEqual(lines, want) {
		t.Errorf("findings at lines %v, want %v\n%s", lines, want, out)
	}
}
