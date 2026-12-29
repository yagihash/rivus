package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// The function that strings.Map calls is given the runes of the text: `func(r rune) rune` takes and gives numbers only, so the
// data of a source stops at the character read there. The call of strings.Map is told (numeric_stop, char_read_in_callee), so that
// the flow that is not followed is not a silent miss. A callback that gives a bool (strings.IndexFunc) carries nothing out: no note.
func TestCharReadInStringsMapCallbackNote(t *testing.T) {
	t.Parallel()
	app := t.TempDir()
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"
	"strings"
)

func viaMap(r *http.Request) {
	exec.Command(strings.Map(func(c rune) rune { return c + 1 }, r.URL.Query().Get("q"))).Run()
}

func viaIndex(r *http.Request) {
	i := strings.IndexFunc(r.URL.Query().Get("q"), func(c rune) bool { return c == 'a' })
	_ = i
}

func main() {
	http.HandleFunc("/m", func(w http.ResponseWriter, r *http.Request) { viaMap(r) })
	http.HandleFunc("/i", func(w http.ResponseWriter, r *http.Request) { viaIndex(r) })
	http.ListenAndServe(":0", nil)
}
`)
	run := func(args ...string) charBridgeReport {
		t.Helper()
		out := runIn(t, binary, app, nil, append([]string{"analyze"}, append(args, "./...")...)...)
		var r charBridgeReport
		if err := json.Unmarshal(out, &r); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return r
	}
	var got []string
	for _, u := range run("-char-taint=false").Uncertainties {
		if strings.Contains(u.Func, "$") {
			continue // the handlers: they pass the request itself, which is a source by its type
		}
		if u.Kind == "numeric_stop" && strings.HasPrefix(u.Detail, "char_read_in_callee: ") {
			got = append(got, u.Func[strings.LastIndex(u.Func, ".")+1:])
		}
	}
	if strings.Join(got, ",") != "viaMap" {
		t.Errorf("notes on %q, want viaMap only", got)
	}
	if got := run("-numeric-taint"); len(got.notes()) != 0 {
		t.Errorf("-numeric-taint: notes %q, want none", got.notes())
	}
}
