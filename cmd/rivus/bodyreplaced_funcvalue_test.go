package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// A project that gives a function of a package whose body is replaced (example.com/lib) to another function of it as a
// value: lib.Collect calls the function it is given (the model's row of calls), and the functions given are ToMap (a
// boundary), Pass (a flow from its operand to its result), Drop (a row that says nothing flows), Bare (no row) and the
// generic PassG[T].
func writeFuncValueProject(t *testing.T, root string) {
	t.Helper()
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	write(t, filepath.Join(lib, "go.mod"), "module example.com/lib\n\ngo 1.21\n")
	write(t, filepath.Join(lib, "lib.go"), `package lib

func Collect(s string, f func(string) string) string { return f(s) }

func ToMap(s string) string { return s }

func Pass(s string) string { return s }

func Drop(s string) string { return "ok" }

func Bare(s string) string { return s }

func PassG[T any](s T) T { return s }
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/lib"
)

func main() {
	http.HandleFunc("/pass", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		exec.Command(lib.Collect(q, lib.Pass)).Run()
	})
	http.HandleFunc("/drop", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		exec.Command(lib.Collect(q, lib.Drop)).Run()
	})
	http.HandleFunc("/bare", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		exec.Command(lib.Collect(q, lib.Bare)).Run()
	})
	http.HandleFunc("/map", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		lib.Collect(q, lib.ToMap)
	})
	http.HandleFunc("/generic", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		exec.Command(lib.Collect(q, lib.PassG[string])).Run()
	})
	http.HandleFunc("/closure", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		lib.Collect(q, func(s string) string { return lib.ToMap(s) })
	})
}
`)
}

const fvRules = `model: test/funcvalue
language: go
library: {module: example.com/lib}
bodies:
  default: replaced_by_rows
  packages: [example.com/lib]
  reason: the body is the model
entries:
  - function: example.com/lib.Collect
    calls: [{function_at: arg1, with: [arg0], return_to: result}]
  - function: example.com/lib.ToMap
    moves: none
    value_from: [{label: store.read, at: result}]
  - function: example.com/lib.Pass
    moves: [{from: arg0, to: result}]
  - function: example.com/lib.PassG
    moves: [{from: arg0, to: result}]
  - function: example.com/lib.Drop
    moves: none
`

type fvReport struct {
	Findings []struct {
		Sink struct {
			Position struct {
				Line int `json:"line"`
			} `json:"position"`
		} `json:"sink"`
	} `json:"findings"`
	Uncertainties []struct {
		Kind     string `json:"kind"`
		Detail   string `json:"detail"`
		Symbol   string `json:"symbol"`
		Position struct {
			Line int `json:"line"`
		} `json:"position"`
	} `json:"uncertainties"`
}

// The function of the replaced package that is given as a value is the row of its own model: Pass carries what goes in to the
// result (a finding), Drop says nothing flows (none), ToMap is a boundary (as when it is called in a closure), a function
// without a row is unmodeled_library_call, and an instance of a generic one is named by the generic (PassG[string] is PassG).
func TestBodyReplacedFunctionValueTakesTheRowOfThatFunction(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFuncValueProject(t, root)
	app := filepath.Join(root, "app")
	rules := brRules(t, app, "fv.yaml", fvRules)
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
	// /pass (13), /bare (21: what goes in comes out), /generic (29: the row of PassG); not /drop (17): its row says nothing flows
	if want := []int{13, 21, 29}; !reflect.DeepEqual(lines, want) {
		t.Errorf("findings at lines %v, want %v", lines, want)
	}
	notes := map[string][]int{}
	for _, u := range got.Uncertainties {
		if strings.HasPrefix(u.Symbol, "example.com/lib.") && u.Kind != "assumed_call" {
			k := u.Kind + " " + u.Symbol
			notes[k] = append(notes[k], u.Position.Line)
		}
	}
	// ToMap: at the function value (line 25) and in the closure (33); Bare has no row; PassG has one
	want := map[string][]int{
		"stored_data_boundary example.com/lib.ToMap":  {25, 33},
		"unmodeled_library_call example.com/lib.Bare": {21},
	}
	if !reflect.DeepEqual(notes, want) {
		t.Errorf("notes about the functions of the package:\n got %v\nwant %v", notes, want)
	}
	for _, u := range got.Uncertainties {
		if u.Kind == "assumed_call" && strings.Contains(u.Detail, "is not known here") {
			t.Errorf("the function given is one of the package, and it is said not to be known: line %d: %s", u.Position.Line, u.Detail)
		}
	}
}
