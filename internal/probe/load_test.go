package probe

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestRowsOfAnyMajorAreProbedForTheMajorsThatAreRequired(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"go.mod":     "module example.com/m\n\ngo 1.27\n\nrequire example.com/lib/v3 v3.0.0\n\nreplace example.com/lib/v3 => ./lib\n",
		"lib/go.mod": "module example.com/lib/v3\n\ngo 1.27\n",
		"lib/p/p.go": "package p\n\nfunc F(s string) string { return s }\n",
		"m.go":       "package m\n\nimport _ \"example.com/lib/v3/p\"\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// a module with a vendor directory, where the go command does not list all modules by default
	vendored := t.TempDir()
	for name, data := range map[string]string{
		"go.mod":             "module example.com/m\n\ngo 1.27\n\nrequire example.com/lib/v3 v3.0.0\n\nreplace example.com/lib/v3 => " + filepath.Join(dir, "lib") + "\n",
		"vendor/modules.txt": "# example.com/lib/v3 v3.0.0 => " + filepath.Join(dir, "lib") + "\n## explicit; go 1.27\n",
	} {
		path := filepath.Join(vendored, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := expandMajors(context.Background(), vendored, map[string][]string{"example.com/lib/v*/p": {"example.com/lib/v*/p.F"}}); err != nil || got["example.com/lib/v3/p"] == nil {
		t.Errorf("vendored: %q, %v", got, err)
	}
	got, err := expandMajors(context.Background(), dir, map[string][]string{
		"example.com/lib/v*/p":    {"example.com/lib/v*/p.F"},
		"example.com/absent/v*/p": {"example.com/absent/v*/p.F"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"example.com/lib/v3/p":    {"example.com/lib/v3/p.F"},
		"example.com/absent/v*/p": {"example.com/absent/v*/p.F"},
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("%q", got)
	}
	if missing, err := loadable(context.Background(), dir, "example.com/lib/v3/p"); missing != nil || err != nil {
		t.Errorf("a required package: %v, %v", missing, err)
	}
	for _, p := range []string{"example.com/absent/v*/p", "example.com/absent/p"} {
		if missing, err := loadable(context.Background(), dir, p); missing == nil || err != nil {
			t.Errorf("%s: %v, %v", p, missing, err)
		}
	}
}

// A package that cannot be loaded is said apart from one that failed, and from functions without a body.
func TestEachSaysWhatCannotBeLoadedAndWhatItDidNotBegin(t *testing.T) {
	rows := filepath.Join(t.TempDir(), "rows.yaml")
	if err := os.WriteFile(rows, []byte("model: example.com/m\nlanguage: go\nentries:\n    - function: example.com/absent.F\n      moves:\n        - from: arg0\n          to: result\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Dir: "testdata/lib", RuleFiles: []string{rows}}
	reports := probeEach(t, cfg, Limits{})
	if len(reports) != 1 || reports[0].Outcome != NotLoaded || reports[0].Err == "" || reports[0].Report != nil {
		t.Fatalf("%+v", reports)
	}
	if tally := TallyOf(reports); tally.NotLoaded != 1 || tally.Failed+tally.NoBody != 0 {
		t.Errorf("%+v", tally)
	}
	late := probeEach(t, cfg, Limits{Until: time.Now()})
	if len(late) != 1 || late[0].Outcome != NotStarted || TallyOf(late).NotStarted != 1 {
		t.Errorf("%+v", late)
	}
	// an earlier report is taken as it is, unless it is of other rows
	had := PackageReport{Package: "example.com/absent", Symbols: []string{"example.com/absent.F"}, Outcome: Done, Report: &Report{}}
	again := probeEach(t, cfg, Limits{Until: time.Now(), Have: map[string]PackageReport{had.Package: had}})
	if !reflect.DeepEqual(again, []PackageReport{had}) {
		t.Errorf("%+v", again)
	}
	had.Symbols = []string{"example.com/absent.G"}
	if _, err := Each(context.Background(), cfg, Limits{Have: map[string]PackageReport{had.Package: had}}, []string{os.Args[0]}, nil); err == nil {
		t.Error("a report of other rows was taken")
	}
}
