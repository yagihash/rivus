package main

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// A function that has a sink, and takes a text that it only parses (strconv.Atoi) or tests (strings.HasPrefix), hands nothing to the sink that carries the
// text: the data of a source stops at the number or the bool, so the flow is not followed without -numeric-taint. The caller is told
// (numeric_stop, number_stop_in_callee), so that the lost flow is not a silent miss. A function with no sink (a check) loses nothing
// that a caller would look for, and a function that passes the text on to the sink too is a finding: no note for either. A function
// that only passes the text on (through) has no note of its own: its callers are told.
func TestNumberStopInCalleeNote(t *testing.T) {
	app := t.TempDir()
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"
	"strconv"
	"strings"
)

func measure(s string) {
	n, _ := strconv.Atoi(s)
	exec.Command(strconv.Itoa(n)).Run()
}

func compare(s string) {
	n := 0
	if strings.HasPrefix(s, "a") {
		n = 1
	}
	exec.Command(strconv.Itoa(n)).Run()
}

func through(s string) { measure(s) }

// reads a character and nothing leaves: carriesOut is false, so CharStopped leaves it out and NumberStopped holds it
func firstDigit(s string) {
	exec.Command(strconv.Itoa(int(s[0] - '0'))).Run()
}

var kept string

// a reader of kept: a variable that nothing reads is not an exit (the engine drops what is written to it)
func readKept() string { return kept }

// the text goes to a global too: it has an exit, so no note
func keeps(s string) {
	kept = s
	n, _ := strconv.Atoi(s)
	exec.Command(strconv.Itoa(n)).Run()
}

func check(s string) bool { return strings.HasPrefix(s, "a") }

func both(s string) {
	exec.Command(s).Run()
	n, _ := strconv.Atoi(s)
	exec.Command(strconv.Itoa(n)).Run()
}

func viaMeasure(r *http.Request) { measure(r.URL.Query().Get("q")) }
func viaCompare(r *http.Request) { compare(r.URL.Query().Get("q")) }
func viaThrough(r *http.Request) { through(r.URL.Query().Get("q")) }
func viaCheck(r *http.Request)   { check(r.URL.Query().Get("q")) }
func viaBoth(r *http.Request)    { both(r.URL.Query().Get("q")) }
func viaDigit(r *http.Request)   { firstDigit(r.URL.Query().Get("q")) }
func viaKeeps(r *http.Request)   { keeps(r.URL.Query().Get("q")) }

func main() {
	http.HandleFunc("/m", func(w http.ResponseWriter, r *http.Request) { viaMeasure(r) })
	http.HandleFunc("/c", func(w http.ResponseWriter, r *http.Request) { viaCompare(r) })
	http.HandleFunc("/t", func(w http.ResponseWriter, r *http.Request) { viaThrough(r) })
	http.HandleFunc("/k", func(w http.ResponseWriter, r *http.Request) { viaCheck(r) })
	http.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) { viaBoth(r) })
	http.HandleFunc("/d", func(w http.ResponseWriter, r *http.Request) { viaDigit(r) })
	http.HandleFunc("/g", func(w http.ResponseWriter, r *http.Request) { viaKeeps(r); _ = readKept() })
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
	notes := func(r charBridgeReport) string {
		var got []string
		for _, u := range r.Uncertainties {
			if u.Kind == "numeric_stop" && strings.HasPrefix(u.Detail, "number_stop_in_callee: ") && !strings.Contains(u.Func, "$") {
				got = append(got, u.Func[strings.LastIndex(u.Func, ".")+1:]+": "+strings.TrimPrefix(strings.SplitN(u.Detail, ": the data", 2)[0], "number_stop_in_callee: "))
			}
		}
		sort.Strings(got)
		return strings.Join(got, ",")
	}
	got := notes(run())
	want := "viaCompare: example.com/app.compare,viaDigit: example.com/app.firstDigit,viaMeasure: example.com/app.measure,viaThrough: example.com/app.measure"
	if got != want {
		t.Errorf("notes %q, want %q", got, want)
	}
	if got := notes(run("-numeric-taint")); got != "" {
		t.Errorf("-numeric-taint: notes %q, want none", got)
	}
}
