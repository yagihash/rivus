package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Under a //line directive every place of the output says, beside the file that holds the code, the place that the
// directive gives, read from a graph file too; a place with no directive over it does not. The program is one as
// goyacc writes it, plain and with cgo. The graph file is indexed with the tests, which loads the package twice.
func TestDirectivePositionsInTheOutput(t *testing.T) {
	t.Parallel()
	// the directive is on line 12: line 13 is line 100 of parse.y, which is not there
	const code = `
import (
	"net/http"
	"os/exec"
)

func plain(w http.ResponseWriter, r *http.Request) {
	exec.Command(r.FormValue("p")).Run()
}

//line parse.y:100
func h(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("a")
	exec.Command(hook(v)).Run()
}

var hook func(string) string

func main() {
	http.HandleFunc("/", h)
	http.HandleFunc("/p", plain)
}
`
	for name, head := range map[string]string{
		"plain": "package main\n",
		"cgo":   "package main; import \"C\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{"go.mod": "module ex/dp\n\ngo 1.22\n", "y.go": head + code,
				"y_test.go": "package main\n\nimport \"testing\"\n\nfunc TestMain_(t *testing.T) { main() }\n"})
			run := func(args ...string) []byte {
				cmd := exec.Command(binary, append([]string{args[0], "-C", dir}, args[1:]...)...)
				cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
				out, err := cmd.Output()
				if ee, ok := err.(*exec.ExitError); err != nil && (!ok || ee.ExitCode() != 1) {
					// only the first run tells whether cgo works: a later failure is one of rivus
					if name == "cgo" && args[0] == "analyze" {
						t.Skipf("cgo does not work here: %v", err)
					}
					t.Fatalf("%v: %v", args, err)
				}
				return out
			}
			analyzed := run("analyze", "./...")
			if name == "cgo" && strings.Contains(string(analyzed), "could not import C") {
				t.Skip("cgo does not work here")
			}
			bookmarks := filepath.Join(t.TempDir(), "bookmarks.json")
			if err := os.WriteFile(bookmarks, analyzed, 0o644); err != nil {
				t.Fatal(err)
			}
			db := filepath.Join(t.TempDir(), "g.db")
			run("index", "-flow", "-tests", "-db", db, "./...")
			for command, out := range map[string][]byte{
				"query -db":   run("query", "-db", db, "-sink", "os/exec.Command"),
				"resolve -db": run("resolve", "-db", db, "-bookmarks", bookmarks),
				"analyze":     analyzed,
				"sites":       run("sites", "./..."),
				"query":       run("query", "-sink", "os/exec.Command", "./..."),
				"resolve":     run("resolve", "-bookmarks", bookmarks, "./..."),
			} {
				var doc any
				if err := json.Unmarshal(out, &doc); err != nil {
					t.Fatalf("%s: %v", command, err)
				}
				directed, plain := checkDirectivePositions(t, command, doc)
				if directed == 0 || plain == 0 {
					t.Errorf("%s: %d places under the directive, %d elsewhere", command, directed, plain)
				}
			}
		})
	}
}

// checkDirectivePositions checks each place of y.go in a JSON output of TestDirectivePositionsInTheOutput, and counts
// those under its directive and the others.
func checkDirectivePositions(t *testing.T, command string, x any) (directed, plain int) {
	t.Helper()
	add := func(v any) {
		d, p := checkDirectivePositions(t, command, v)
		directed, plain = directed+d, plain+p
	}
	switch x := x.(type) {
	case []any:
		for _, v := range x {
			add(v)
		}
	case map[string]any:
		for _, v := range x {
			add(v)
		}
		line, ok := x["line"].(float64)
		if _, offset := x["offset"]; !ok || !offset || x["file"] != "y.go" {
			break
		}
		got, has := x["directive_position"].(map[string]any)
		switch {
		case line <= 12:
			plain++
			if has {
				t.Errorf("%s: line %v has %v", command, line, got)
			}
		case !has || got["file"] != "parse.y" || got["line"] != line+87 || got["column"] != nil:
			t.Errorf("%s: line %v has %v", command, line, got)
		default:
			directed++
		}
	}
	return directed, plain
}
