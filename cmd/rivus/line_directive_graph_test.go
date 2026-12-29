package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A goyacc-like file, where a person reads parser.y. The graph is asked at either place, and a bookmark that was kept
// when the position of the sink was still the directive's (parser.y:10) is found: resolve matches fingerprints only.
func TestLineDirectiveTargetsAndOldBookmarks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"go.mod": "module ex/yacc\n\ngo 1.22\n", "parser.go": `package main

import (
	"net/http"
	"os/exec"
)

func h(w http.ResponseWriter, r *http.Request) {
//line parser.y:10
	exec.Command(r.FormValue("a")).Run()
}

func main() { http.HandleFunc("/", h) }
`})
	run := func(out any, args ...string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
		b, err := cmd.Output()
		if ee, ok := err.(*exec.ExitError); err != nil && (!ok || ee.ExitCode() != 1) {
			t.Fatalf("%v: %v", args, err)
		}
		if out != nil {
			if err := json.Unmarshal(b, out); err != nil {
				t.Fatalf("%v: %v: %s", args, err, b)
			}
		}
	}

	db := filepath.Join(t.TempDir(), "g.db")
	run(nil, "index", "-C", dir, "-db", db, "./...")
	for _, place := range []string{"parser.y:10", "parser.go:10"} {
		var got struct {
			Ambiguous []struct{ At, In string }
		}
		run(&got, "graph", "callees", "-db", db, place)
		if len(got.Ambiguous) != 3 || got.Ambiguous[0].At != "parser.go:10:14" || got.Ambiguous[0].In != "ex/yacc.h" {
			t.Errorf("%s: %+v", place, got.Ambiguous)
		}
	}

	bookmark := filepath.Join(t.TempDir(), "bookmark.json")
	if err := os.WriteFile(bookmark, []byte(`{"id": "f1:099bc9064ffdc144a583",
 "source": {"id": "s2:fd8ac1b5027e77e3e3f3", "symbol": "*net/http.Request", "func": "ex/yacc.h",
  "position": {"file": "parser.go", "line": 8, "column": 31, "offset": 79},
  "fingerprint": {"content@2": "fd8ac1b5027e77e3e3f3", "structural@2": "8c1423a762ed6d8e6546"}},
 "sink": {"id": "s2:b50852a2ec4b54ded102", "symbol": "os/exec.Command", "func": "ex/yacc.h",
  "position": {"file": "parser.y", "line": 10, "column": 0, "offset": 130},
  "fingerprint": {"content@2": "b50852a2ec4b54ded102", "structural@2": "28edd10bf68a051ab234"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var res struct {
		Results []struct {
			Status string
			Flow   struct{ Status string }
		}
	}
	run(&res, "resolve", "-C", dir, "-bookmarks", bookmark, "./...")
	if len(res.Results) != 1 || res.Results[0].Status != "unchanged" || res.Results[0].Flow.Status != "present" {
		t.Errorf("%+v", res.Results)
	}
}
