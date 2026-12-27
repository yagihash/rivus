package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// A model that has shared_fields (the results it names hold one cell) and says that its first result is the storage of an
// operand (alias) gets both: a write through the first result is read through the operand (alias) and through the other result
// (the shared cell), and a second call has a cell of its own.
func TestSharedFieldsAndAliasOfOneModelBothTakeEffect(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	write(t, filepath.Join(lib, "go.mod"), "module example.com/lib\n\ngo 1.21\n")
	write(t, filepath.Join(lib, "lib.go"), "package lib\n\nfunc Pair(p *string) (*string, *string) { return p, p }\n")
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/lib"
)

func main() {
	http.HandleFunc("/alias", func(w http.ResponseWriter, r *http.Request) {
		var s string
		a, _ := lib.Pair(&s)
		*a = r.URL.Query().Get("q")
		exec.Command(s).Run()
	})
	http.HandleFunc("/shared", func(w http.ResponseWriter, r *http.Request) {
		var s string
		a, b := lib.Pair(&s)
		*a = r.URL.Query().Get("q")
		exec.Command(*b).Run()
	})
	http.HandleFunc("/other", func(w http.ResponseWriter, r *http.Request) {
		var s, t string
		a, _ := lib.Pair(&s)
		_, b := lib.Pair(&t)
		*a = r.URL.Query().Get("q")
		exec.Command(*b).Run()
	})
}
`)
	rules := brRules(t, app, "sharedalias.yaml", `model: test/sharedalias
language: go
library: {module: example.com/lib}
bodies:
  default: replaced_by_rows
  packages: [example.com/lib]
  reason: the body is the model
entries:
  - function: example.com/lib.Pair
    shared_fields: [0, 1]
    moves: [{from: arg0, to: result0, alias: true}]
`)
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
	// /alias (15) through the operand, /shared (21) through the other result; not /other (29): the second call has a cell of its own
	if want := []int{15, 21}; !reflect.DeepEqual(lines, want) {
		t.Errorf("findings at lines %v, want %v\n%s", lines, want, out)
	}
}
