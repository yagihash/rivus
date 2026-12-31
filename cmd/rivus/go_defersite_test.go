package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The sink that a go or defer statement calls directly is at the keyword of the statement. The arguments are the ones of
// the time of the statement: a value written after it does not reach.
func TestGoDeferSinkPosition(t *testing.T) {
	t.Parallel()
	const src = `package main

import (
	"net/http"
	"os"
)

func deferred(_ http.ResponseWriter, r *http.Request) {
	x := r.FormValue("a")
	defer os.Remove(x) // @sink
	x = "c"
}

func deferredControl(_ http.ResponseWriter, r *http.Request) {
	x, y := "c", r.FormValue("a")
	defer os.Remove(x)
	x = y
}

func spawned(_ http.ResponseWriter, r *http.Request) {
	x := r.FormValue("a")
	go os.Remove(x) // @sink
	x = "c"
}

func spawnedControl(_ http.ResponseWriter, r *http.Request) {
	x, y := "c", r.FormValue("a")
	go os.Remove(x)
	x = y
}

func main() {
	http.HandleFunc("/a", deferred)
	http.HandleFunc("/b", deferredControl)
	http.HandleFunc("/c", spawned)
	http.HandleFunc("/d", spawnedControl)
}
`
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module example.com/site\n\ngo 1.27\n", "main.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var want []string
	for i, l := range strings.Split(src, "\n") {
		if strings.Contains(l, "// @sink") {
			// the keyword is after one tab
			want = append(want, strconv.Itoa(i+1)+":2")
		}
	}
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-no-project-rules", "-C", dir, ".")
	var got []string
	for _, f := range rep.Findings {
		got = append(got, strconv.Itoa(f.Sink.Position.Line)+":"+strconv.Itoa(f.Sink.Position.Column))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("sinks at %v, want %v", got, want)
	}
}
