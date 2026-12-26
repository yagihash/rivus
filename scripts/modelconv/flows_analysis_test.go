package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// loaded is the program of a module that has the one file.
func loaded(t *testing.T, source string) (*gossa.Program, *ir.Program) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module example.com/app\n\ngo 1.27\n", "main.go": source} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	prog, err := goir.Load(dir, []string{"./..."}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", prog.LoadErrors)
	}
	code, err := goir.Extract(prog, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	return prog, code
}

const bodies = `package main

import (
	"mime"
	"net/http"
	"os"
)

// drop loses what it is given.
func drop(s string) string { return "" }

func readBody(w http.ResponseWriter, r *http.Request) {
	os.Open(drop(r.FormValue("q")))
}

func noBody(w http.ResponseWriter, r *http.Request) {
	os.Open(mime.FormatMediaType(r.FormValue("q"), nil))
}

func main() {}
`

// A row with flows_unless_body is converted to read_anyway, and stands only where the body is not read: the project's
// own function is told by its body, and a function of a dependency that was not read by the row.
func TestConvertedRowStandsWhereTheBodyIsNotRead(t *testing.T) {
	prog, code := loaded(t, bodies)
	shipped, err := shippedSets()
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		unlessBody bool
		want       []string // the functions that have a finding
	}{
		"unless the body is read": {true, []string{"example.com/app.noBody"}},
		"a row of every call":     {false, []string{"example.com/app.noBody", "example.com/app.readBody"}},
	} {
		t.Run(name, func(t *testing.T) {
			flow := []model.Flow{{From: "arg0", To: "result"}}
			made := madeSet("go",
				model.Propagator{Symbol: "example.com/app.drop", Flows: flow, FlowsUnlessBody: c.unlessBody},
				model.Propagator{Symbol: "mime.FormatMediaType", Flows: flow, FlowsUnlessBody: c.unlessBody})
			_, read := convertAndRead(t, []*model.RuleSet{made})
			findings, notes := analyzed(t, prog, code, slices.Concat(shipped, read))
			var got []string
			for _, f := range findings {
				for _, fn := range []string{"example.com/app.noBody", "example.com/app.readBody"} {
					if strings.Contains(f, `"symbol":"os.Open","func":"`+fn+`"`) {
						got = append(got, fn)
					}
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("findings in %v, want %v", got, c.want)
			}
			// the row is what the dependency is told by, not the guess for a function without one
			if slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, `"symbol":"mime.FormatMediaType"`) }) {
				t.Errorf("notes of mime.FormatMediaType: %v", notes)
			}
		})
	}
}
