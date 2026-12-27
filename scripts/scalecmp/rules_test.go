package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
)

// The two files written for a generated input load, and give the two sources and the two sinks of the harness, whose
// value is the argument 1.
func TestWrittenRulesLoad(t *testing.T) {
	for name, model := range map[string]string{"go": goRules, "dart": dartRules, "rust": fmt.Sprintf(rustRulesTmpl, "scalebench")} {
		dir := t.TempDir()
		if err := writeRules(dir, model); err != nil {
			t.Fatal(err)
		}
		var files []modelfile.File
		for _, f := range []string{"rules.yaml", "rules.rules.yaml"} {
			data, err := os.ReadFile(filepath.Join(dir, f))
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, modelfile.File{Name: f, Data: data})
		}
		layering, err := builtin.Layer(files, modelfile.Options{})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		set, err := layering.UserRuleSet("rules.yaml")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var args [][]int
		for _, s := range set.Sinks {
			if s.Category == "bench" {
				args = append(args, s.Args)
			}
		}
		if len(set.Sources) != 2 || len(args) != 2 || !slices.Equal(args[0], []int{1}) || !slices.Equal(args[1], []int{1}) {
			t.Errorf("%s: sources %d, args of the sinks of bench %v", name, len(set.Sources), args)
		}
	}
}

// rivus is given both files on every language's generated input.
func TestRivusArgsPassBothRuleFiles(t *testing.T) {
	for name, args := range map[string][]string{"go": rivusArgs, "dart": dartRivusArgs, "rust": rustRivusArgs} {
		if line := strings.Join(args, " "); !strings.Contains(line, " -rules rules.yaml -rules rules.rules.yaml ") {
			t.Errorf("%s: %s", name, line)
		}
	}
}
