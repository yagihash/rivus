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

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-std-models/sinks: a fixed case for each sink row of the standard-library models. Each directory <package>/<function>/ holds
// an expect.tsv (`# target <symbol>`, `# category <category>`, then a line `<variant> <findings>`) and one `main` package for each
// variant. Unlike TestStdModelFixtures the run keeps the built-in sinks (only the sources are the lab's), so a variant with a tainted
// address or path finds the row's sink, and a control (the network, the name given to an os.Root) finds none.
func TestStdSinkFixtures(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-std-models", "sinks")
	type want struct {
		target, category string
		n                int
	}
	wants := map[string]want{} // "<package>/<function>/<variant>"
	exps, err := filepath.Glob(filepath.Join(dir, "*", "*", "expect.tsv"))
	if err != nil || len(exps) == 0 {
		t.Fatalf("no expect.tsv in %s: %v", dir, err)
	}
	for _, e := range exps {
		f, err := os.Open(e)
		if err != nil {
			t.Fatal(err)
		}
		var target, category string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			cols := strings.Split(sc.Text(), "\t")
			switch {
			case cols[0] == "# target" && len(cols) == 2:
				target = cols[1]
			case cols[0] == "# category" && len(cols) == 2:
				category = cols[1]
			case strings.HasPrefix(cols[0], "#") || len(cols) < 2:
			default:
				n, err := strconv.Atoi(cols[1])
				if err != nil || target == "" || category == "" {
					t.Fatalf("%s: %q: want a target, a category and a count", e, sc.Text())
				}
				wants[path.Join(filepath.ToSlash(filepath.Dir(mustRel(t, dir, e))), cols[0])] = want{target, category, n}
			}
		}
		f.Close()
	}
	out := runIn(t, binary, dir, nil, "analyze", "-no-project-rules", "-rules", labSourcesFile(t, filepath.Join(dir, "..", "lab.yaml")), "-workers", "2", "-detail", "summary", "./...")
	var res struct {
		Findings []struct {
			Category string `json:"category"`
			Sink     struct {
				Symbol   string
				Position struct{ File string } `json:"position"`
			} `json:"sink"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, f := range res.Findings {
		k := path.Dir(f.Sink.Position.File)
		got[k]++
		if w, ok := wants[k]; ok && w.n > 0 && (f.Sink.Symbol != w.target || f.Category != w.category) {
			t.Errorf("%s: finding at %s (%s), want %s (%s)", k, f.Sink.Symbol, f.Category, w.target, w.category)
		}
	}
	for k, w := range wants {
		if got[k] != w.n {
			t.Errorf("%s (%s): %d findings, want %d", k, w.target, got[k], w.n)
		}
	}
	for k := range got {
		if _, ok := wants[k]; !ok {
			t.Errorf("%s: findings in a directory with no expectation", k)
		}
	}
}

// labSourcesFile writes the values from outside of lab.yaml, without its sinks, to a file of the test and gives its path: this
// run keeps the built-in sinks, so the lab's own sinks must not be there, and a second copy of the sources would drift from
// lab.yaml.
func labSourcesFile(t *testing.T, lab string) string {
	t.Helper()
	b, err := os.ReadFile(lab)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Entries []struct {
			Function  string `yaml:"function"`
			ValueFrom []any  `yaml:"value_from"`
			UsedAs    []any  `yaml:"used_as"`
		} `yaml:"entries"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatalf("%s: %v", lab, err)
	}
	var entries []map[string]any
	sinks := 0
	for _, e := range doc.Entries {
		if len(e.ValueFrom) > 0 {
			entries = append(entries, map[string]any{"function": e.Function, "value_from": e.ValueFrom})
		}
		sinks += len(e.UsedAs)
	}
	if len(entries) == 0 || sinks == 0 {
		t.Fatalf("%s: want entries with value_from and entries with used_as", lab)
	}
	sources, err := yaml.Marshal(map[string]any{"model": "rivuslab/lab-sources", "language": "go", "entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "lab-sources.yaml")
	if err := os.WriteFile(out, sources, 0o644); err != nil {
		t.Fatal(err)
	}
	return out
}
