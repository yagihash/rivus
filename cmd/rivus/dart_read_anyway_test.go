package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestReadAnywayReadsTheBodyOfADependency for Dart (testdata/dart/cases/readanyway, with a path dependency): the row of
// a function returns a, its body b.
func TestDartReadAnywayReadsTheBodyOfADependency(t *testing.T) {
	t.Parallel()
	// a path dependency is code of the project: --dep-dir makes it a dependency
	read := dartFixture(t, "readanyway", "--dep-dir", "packages")
	notRead := dartFixture(t, "readanyway", "--dep-dir", "packages", "--no-deps")
	rows, err := os.ReadFile(filepath.Join(read.dir, "rows.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var named []string
	for _, line := range strings.Split(string(rows), "\n") {
		// the source and the sink of the fixture have no moves to keep
		if f, ok := strings.CutPrefix(line, "  - function: "); ok && !strings.HasSuffix(f, `#source"`) && !strings.HasSuffix(f, `#sink"`) {
			named = append(named, "{function: "+f+"}")
		}
	}
	kept := filepath.Join(read.dir, "rows.yaml")
	anyway := writeTemp(t, strings.Replace(string(rows), "entries:\n", "bodies: {read_anyway: ["+strings.Join(named, ", ")+"]}\nentries:\n", 1))
	for name, c := range map[string]struct {
		fx    dartFix
		rules string
		want  []string
		noted []string // the functions with a func_value_into_dependency
	}{
		// the body writes into the list of `cell`, and what `given` passes is not followed into the body of apply
		"read_anyway, the dependency read": {read, anyway,
			[]string{"cell", "depChain", "depDirectB", "depMethodB", "depValueB", "ownDirectB", "ownMethodB", "ownValueB"}, []string{"given"}},
		"read_anyway, the dependency not read": {notRead, anyway,
			[]string{"depChain", "depDirectA", "depMethodA", "depValueA", "ownDirectB", "ownMethodB", "ownValueB"}, nil},
		"rows, the dependency read": {read, kept,
			[]string{"depChain", "depDirectA", "depMethodA", "depValueA", "ownDirectA", "ownDirectB", "ownMethodA", "ownMethodB", "ownValueA"}, nil},
		"rows, the dependency not read": {notRead, kept,
			[]string{"depChain", "depDirectA", "depMethodA", "depValueA", "ownDirectA", "ownDirectB", "ownMethodA", "ownMethodB", "ownValueA"}, nil},
	} {
		rep := c.fx.analyze(t, nil, "-rules", c.rules, "-rules", filepath.Join(c.fx.dir, "rows.rules.yaml"))
		var got, noted []string
		for _, u := range rep.Uncertainties {
			if u.Kind == "func_value_into_dependency" {
				noted = append(noted, u.Func[strings.LastIndex(u.Func, "#")+1:])
			}
		}
		if !slices.Equal(noted, c.noted) {
			t.Errorf("%s: func_value_into_dependency in %v, want %v", name, noted, c.noted)
		}
		for f := range sinkFuncs(rep) {
			got = append(got, f)
		}
		slices.Sort(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %v\nwant %v", name, got, c.want)
		}
	}
}
