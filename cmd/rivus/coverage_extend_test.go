package main

import (
	"strings"
	"testing"
)

// A stub of "rivus models coverage -yaml" extends the row of a function that the run has one for, and is a row of its
// own for another: which files have rows is what the run loads, from a saved index what the flags load.
func TestModelsCoverageStubExtendsTheRowsOfTheRun(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	for name, content := range map[string]string{
		"main/main.go": `package main

import (
	"net/http"
	"os/exec"
)

type runner interface{ Run(string) string }

var r runner

func h(w http.ResponseWriter, req *http.Request) {
	exec.Command("sh", "-c", r.Run(req.URL.Query().Get("q"))).Run()
}

func main() { http.HandleFunc("/", h) }
`,
		"mine.yaml": "model: me/mine\nlanguage: go\nentries:\n  - function: (example.com/tmp/main.runner).Run\n    used_as: [{label: sql.statement, at: arg0}]\n",
	} {
		w.write(name, content)
	}
	const own, extends = `- function: "(example.com/tmp/main.runner).Run"`, `- extend: "(example.com/tmp/main.runner).Run"`
	yaml := func(args ...string) string {
		return string(w.run(append([]string{"models", "coverage", "-yaml"}, args...)...))
	}
	if out := yaml("./main"); !strings.Contains(out, own) {
		t.Errorf("no file has a row:\n%s", out)
	}
	if out := yaml("-rules", "mine.yaml", "./main"); !strings.Contains(out, extends) {
		t.Errorf("the user's file has a row:\n%s", out)
	}
	w.run("index", "-flow", "-db", "index.db", "./main")
	if out := yaml("-db", "index.db", "-stale"); !strings.Contains(out, own) {
		t.Errorf("from an index, no file has a row:\n%s", out)
	}
	if out := yaml("-db", "index.db", "-rules", "mine.yaml", "-stale"); !strings.Contains(out, extends) {
		t.Errorf("from an index, the flags of this command say which rows there are:\n%s", out)
	}
}
