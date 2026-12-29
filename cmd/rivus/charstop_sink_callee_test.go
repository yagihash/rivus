package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// A function that reads a text one character at a time and hands the character straight to a call (a sink in it), with nothing
// in its outputs: the data of a source stops at the read, so the flow to the sink is not followed. The caller is told
// (numeric_stop, char_read_in_callee), so that it is not a silent miss. A function that only checks the characters (no call is
// given one) carries nothing out: no note.
func TestCharReadHandedToCallInCalleeNote(t *testing.T) {
	t.Parallel()
	app := t.TempDir()
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"
	"strings"
	"unicode"
)

func sinkIndex(s string) { exec.Command(string(s[len(s)-1])).Run() }

func sinkRange(s string) {
	for _, r := range s {
		exec.Command(string(r)).Run()
	}
}

func sinkConst(s string) {
	t := s[len(s)-1:]
	exec.Command(string(t[0])).Run()
}

func check(s string) {
	for _, r := range s {
		if r < 'a' {
			return
		}
	}
}

func checkLetter(s string) {
	for _, r := range s {
		if !unicode.IsLetter(r) || strings.ContainsRune("-_", r) {
			return
		}
	}
}

func viaIndex(r *http.Request) { sinkIndex(r.URL.Query().Get("q")) }
func viaRange(r *http.Request) { sinkRange(r.URL.Query().Get("q")) }
func viaConst(r *http.Request) { sinkConst(r.URL.Query().Get("q")) }
func viaCheck(r *http.Request) { check(r.URL.Query().Get("q")) }
func viaLetter(r *http.Request) { checkLetter(r.URL.Query().Get("q")) }

func main() {
	http.HandleFunc("/i", func(w http.ResponseWriter, r *http.Request) { viaIndex(r) })
	http.HandleFunc("/r", func(w http.ResponseWriter, r *http.Request) { viaRange(r) })
	http.HandleFunc("/k", func(w http.ResponseWriter, r *http.Request) { viaConst(r) })
	http.HandleFunc("/c", func(w http.ResponseWriter, r *http.Request) { viaCheck(r) })
	http.HandleFunc("/l", func(w http.ResponseWriter, r *http.Request) { viaLetter(r) })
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
	got := strings.Join(run("-char-taint=false").notes(), ",")
	want := "viaConst: example.com/app.sinkConst,viaIndex: example.com/app.sinkIndex,viaRange: example.com/app.sinkRange"
	if got != want {
		t.Errorf("notes %q, want %q", got, want)
	}
	if got := run("-numeric-taint"); len(got.notes()) != 0 {
		t.Errorf("-numeric-taint: notes %q, want none", got.notes())
	}
}
