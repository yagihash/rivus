package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Where the output names a rule file of the user's, it is pinned byte for byte: testdata/userpaths/<case>.golden holds the
// exit code, the standard error and, of the JSON on the standard output, every object that holds such a name (rewrite with
// -update). The program and the files are testdata/userpaths/app.
//
// Order: the paths sort on both sides of the names that are not of the user's ("-body-replaced", "builtin:..."):
// +first.yaml before, zz-last.yaml after.
//
// No run shows the number that a layering knows a file by ("#user000000", "#file000000") in place of its path, also where
// the user's files are layered again (a pack that comes in after the read, a signature that does not fit).
func TestUserRulePathsInOutput(t *testing.T) {
	t.Parallel()
	const v10 = "github.com/go-playground/validator/v10/..."
	files := []string{"-rules", "zz-last.yaml", "-rules", "+first.yaml", "-rules", "rivus/go/mine.yaml"}
	signed := []string{"-rules", "zz-sig.yaml", "-rules", "1-sig.yaml"}
	// without the pack that the program brings in, the files are layered once
	once := []string{"-rules-exclude", "builtin:go/validator"}
	deps := []string{"-dep-dir", "dep/validator", "-dep-dir", "dep/tele"}
	analyze := func(parts ...[]string) []string {
		return append(slices.Concat(append([][]string{{"analyze"}, deps}, parts...)...), "./main")
	}
	rules := func(file string) []string { return []string{"-rules", "errors/" + file} }
	for _, c := range []struct {
		name    string
		project string // a second rule file of the project, from errors/
		args    []string
		// stderrOnly: the standard output names no file of the user's, and changes with what rivus ships.
		stderrOnly bool
	}{
		{name: "analyze-layered-again", args: analyze(files, []string{"-body-replaced", v10})},
		{name: "analyze-signature", args: analyze(files, signed)},
		{name: "analyze-layered-once", args: analyze(files, once)},
		{name: "analyze-pack", args: analyze([]string{"-rules", "builtin:go/validator", "-body-replaced", v10})},
		{name: "sites", args: append(slices.Concat([]string{"sites"}, deps, files, signed), "./main")},
		{name: "query", args: append(slices.Concat([]string{"query", "-sink", "os/exec.Command"}, deps, files), "./main")},
		{name: "models-coverage", args: append(slices.Concat([]string{"models", "coverage"}, deps, files), "./main")},
		{name: "models-versions", args: slices.Concat([]string{"models", "versions"}, files), stderrOnly: true},
		// items of two files that are put on no value, in rows that do meet the program
		{name: "analyze-unused-checks", args: analyze(files, rules("unused-zz.yaml"), rules("unused-a.yaml"), []string{"-body-replaced", v10})},
		{name: "error-two-rows", args: analyze(rules("twice-zz.yaml"), rules("twice-a.yaml"))},
		{name: "error-unknown-label", args: analyze(rules("unknown-label.yaml"))},
		{name: "error-project", project: "project.yaml", args: analyze()},
		{name: "error-exit-arg-layered-again", args: analyze(rules("exit-arg.yaml"))},
		{name: "error-exit-arg-layered-once", args: analyze(rules("exit-arg.yaml"), once)},
		{name: "error-received-layered-again", args: analyze(rules("received.yaml"))},
		{name: "error-received-layered-once", args: analyze(rules("received.yaml"), once)},
		// the file that is wrong is neither the first nor the last of the paths
		{name: "error-exit-arg-among-files", args: analyze(files, rules("exit-arg.yaml"))},
		{name: "error-received-among-files", args: analyze(files, rules("received.yaml"))},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := userPathsWorkspace(t)
			if c.project != "" {
				data, err := os.ReadFile(filepath.Join(w.dir, "errors", c.project))
				if err != nil {
					t.Fatal(err)
				}
				w.write(".rivus/rules/"+c.project, string(data))
			}
			got := w.pinned(c.args...)
			if c.stderrOnly {
				got, _, _ = strings.Cut(got, "--- stdout\n")
			}
			sameAsUserPathsGolden(t, c.name, got)
		})
	}
}

// The warnings of diff name the rule files of the two results.
func TestUserRulePathsInDiff(t *testing.T) {
	t.Parallel()
	w := userPathsWorkspace(t)
	base := []string{"-dep-dir", "dep/validator", "-dep-dir", "dep/tele", "./main"}
	old := w.analyzeTo("old.json", false, append([]string{"-rules", "1-sig.yaml"}, base...)...)
	cur := w.analyzeTo("new.json", false, append([]string{"-rules", "+first.yaml", "-rules", "rivus/go/mine.yaml", "-rules", "zz-last.yaml"}, base...)...)
	sameAsUserPathsGolden(t, "diff", w.pinned("diff", old, cur))
}

func userPathsWorkspace(t *testing.T) *workspace {
	t.Helper()
	w := &workspace{t: t, dir: t.TempDir()}
	if err := os.CopyFS(w.dir, os.DirFS("testdata/userpaths/app")); err != nil {
		t.Fatal(err)
	}
	// the project's own rule file is stored outside .rivus/, which the repository ignores
	data, err := os.ReadFile("testdata/userpaths/app/project/p.yaml")
	if err != nil {
		t.Fatal(err)
	}
	w.write(".rivus/rules/p.yaml", string(data))
	return w
}

// pinned runs rivus and writes what a golden file holds of the run.
func (w *workspace) pinned(args ...string) string {
	w.t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir, cmd.Stdin = w.dir, noInput()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		w.t.Fatal(err)
	}
	// all that the run printed, not only what the golden file holds of it
	for _, out := range []string{stderr.String(), string(stdout)} {
		for _, number := range []string{"#user", "#file"} {
			if strings.Contains(out, number) {
				w.t.Errorf("rivus %v shows the number of a rule file (%s) in place of its path:\n%s", args, number, out)
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "exit %d\n--- stderr\n%s--- stdout\n", code, stderr.String())
	if len(stdout) > 0 {
		var v any
		if err := json.Unmarshal(stdout, &v); err != nil {
			w.t.Fatalf("rivus %v: %v\n%s", args, err, stdout)
		}
		writeNamed(&b, "", v)
	}
	return b.String()
}

// namesRuleFile says that s holds the name of a rule file, or of what stands where one does.
func namesRuleFile(s string) bool {
	return slices.ContainsFunc([]string{".yaml", "#user", "#file", "-body-replaced"}, func(mark string) bool { return strings.Contains(s, mark) })
}

// writeNamed writes, in the order of the arrays, each object that holds the name of a rule file itself, and each such
// string of an array. No index is written: it would move with every file that rivus adds to what it ships.
func writeNamed(b *strings.Builder, path string, v any) {
	switch v := v.(type) {
	case map[string]any:
		for _, x := range v {
			if s, ok := x.(string); ok && namesRuleFile(s) {
				data, _ := json.Marshal(v)
				fmt.Fprintf(b, "%s: %s\n", path, data)
				return
			}
		}
		for _, k := range slices.Sorted(maps.Keys(v)) {
			writeNamed(b, path+"."+k, v[k])
		}
	case []any:
		for _, x := range v {
			writeNamed(b, path+"[]", x)
		}
	case string:
		if namesRuleFile(v) {
			fmt.Fprintf(b, "%s: %q\n", path, v)
		}
	}
}

func sameAsUserPathsGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "userpaths", name+".golden")
	if *updateDogfoodFlows {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs (rewrite with -update):\n--- got\n%s\n--- want\n%s", path, got, want)
	}
}
