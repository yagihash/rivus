package main

import (
	"slices"
	"testing"
)

// The moves of a row that `read_anyway` names stand for the function only where its body is not read: the project's own
// function is told by its body, which loses the value, and a function of the standard library by the row.
func TestReadAnywayMovesOnlyWhereTheBodyIsNotRead(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("main/main.go", `package main

import (
	"mime"
	"net/http"
	"os"
)

func drop(s string) string { return "" }

func readBody(r *http.Request) { os.Open(drop(r.FormValue("q"))) }

func noBody(r *http.Request) { os.Open(mime.FormatMediaType(r.FormValue("q"), nil)) }

func main() {}
`)
	const entries = `entries:
- function: example.com/tmp/main.drop
  moves: [{from: arg0, to: result}]
- function: mime.FormatMediaType
  moves: [{from: arg0, to: result}]
`
	for name, c := range map[string]struct {
		bodies string
		want   []string // the functions that hold the sink of a finding
	}{
		"read_anyway":      {"bodies: {read_anyway: [{function: example.com/tmp/main.drop}, {function: mime.FormatMediaType}]}\n", []string{"noBody"}},
		"rows of any call": {"", []string{"noBody", "readBody"}},
	} {
		w.write(name+".yaml", userModelHead+c.bodies+entries)
		if got := found(t, w.run("analyze", "-rules", name+".yaml", "./main")); !slices.Equal(got, c.want) {
			t.Errorf("%s: findings in %v, want %v", name, got, c.want)
		}
	}
}
