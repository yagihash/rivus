package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-std-models: a fixed case for each kind of row of the standard-library models (go-std-*.yaml). Each directory
// <package>/<function>/ holds an expect.tsv (`# target <symbol>`, then a line `<variant> <findings without the model> <findings with it>`)
// and one `main` package for each variant that calls the target between a source and a sink of lab.yaml. The run is
// with the built-in models, so the third column is what the model gives: the number of findings is the one of that column
// and the target is no longer an unmodeled library call (what the model says about the function, not a guess).
func TestStdModelFixtures(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-std-models")
	type want struct {
		target string
		n      int
	}
	wants := map[string]want{} // "<package>/<function>/<variant>" -> the target and the number of findings
	exps, err := filepath.Glob(filepath.Join(dir, "*", "*", "expect.tsv"))
	if err != nil || len(exps) == 0 {
		t.Fatalf("no expect.tsv in %s: %v", dir, err)
	}
	for _, e := range exps {
		f, err := os.Open(e)
		if err != nil {
			t.Fatal(err)
		}
		target := ""
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			cols := strings.Split(sc.Text(), "\t")
			switch {
			case cols[0] == "# target" && len(cols) == 2:
				target = cols[1]
			case strings.HasPrefix(cols[0], "#") || len(cols) < 3:
			default:
				n, err := strconv.Atoi(cols[2])
				if err != nil || target == "" {
					t.Fatalf("%s: %q: want a target and a count", e, sc.Text())
				}
				wants[path.Join(filepath.ToSlash(filepath.Dir(mustRel(t, dir, e))), cols[0])] = want{target, n}
			}
		}
		f.Close()
	}
	out := runIn(t, binary, dir, nil, "analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-rules", "lab.yaml", "-rules", "lab.rules.yaml", "-workers", "2", "-detail", "summary", "./...")
	var res struct {
		Findings []struct {
			Sink struct {
				Position struct{ File string } `json:"position"`
			} `json:"sink"`
		} `json:"findings"`
		Uncertainties []struct {
			Kind   string `json:"kind"`
			Symbol string `json:"symbol"`
			Func   string `json:"func"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, f := range res.Findings {
		got[path.Dir(f.Sink.Position.File)]++
	}
	for k, w := range wants {
		if got[k] != w.n {
			t.Errorf("%s (%s): %d findings, want %d", k, w.target, got[k], w.n)
		}
		for _, u := range res.Uncertainties {
			if u.Kind == "unmodeled_library_call" && u.Symbol == w.target && strings.HasPrefix(u.Func, "rivuslab/"+k+".") {
				t.Errorf("%s: %s is still an unmodeled library call", k, w.target)
			}
		}
	}
	for k := range got {
		if _, ok := wants[k]; !ok {
			t.Errorf("%s: findings in a directory with no expectation", k)
		}
	}
}

func mustRel(t *testing.T, base, p string) string {
	t.Helper()
	r, err := filepath.Rel(base, p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
