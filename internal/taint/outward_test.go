package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// A main closes its own package only, and internal/ only when the whole module is read (testdata/go/outward: the
// comment of a sink says which way it goes).
func TestAMainClosesItsOwnPackageOnly(t *testing.T) {
	dir := filepath.Join(testutil.Testdata(), "outward")
	found := marked(t, dir, "// found")
	for _, c := range []struct {
		name     string
		patterns []string
		want     []string
	}{
		{"the whole module", []string{"./..."}, found},
		{"some of its packages", []string{".", "./cmd/...", "./internal/..."}, slices.Sorted(slices.Values(append(slices.Clone(found), marked(t, dir, "// unreached in a whole module")...)))},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := sinksReached(t, dir, c.patterns...); !slices.Equal(got, c.want) {
				t.Errorf("sinks reached: %v, want %v", got, c.want)
			}
		})
	}
}

// marked are the places (file:line) of testdata/go/outward whose comment has the mark.
func marked(t *testing.T, dir, mark string) []string {
	var out []string
	for _, file := range []string{"lib.go", "internal/run/run.go", "cmd/tool/main.go"} {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, mark) {
				out = append(out, file+":"+strconv.Itoa(i+1))
			}
		}
	}
	slices.Sort(out)
	return out
}

func sinksReached(t *testing.T, dir string, patterns ...string) []string {
	rules := testutil.Layered(t, nil)
	prog := loadIR(t, dir, patterns...)
	rules.Expand(prog.gossa, 0)
	var got []string
	for _, f := range prog.engine(prog.sites(rules), rules, DefaultOptions()).Run().Findings {
		got = append(got, f.Sink.Position.File+":"+strconv.Itoa(f.Sink.Position.Line))
	}
	slices.Sort(got)
	return slices.Compact(got)
}

// The program beside the library is one of its users, wherever it is: in a module of its own (go.work), the library is
// reached and closed as it is when the program is in its module.
func TestAMainOfAnotherModuleClosesNothingElse(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(testutil.Testdata(), "outward"))); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"go.work":         "go 1.27\n\nuse (\n\t.\n\t./cmd/tool\n)\n",
		"cmd/tool/go.mod": "module example.com/tool\n\ngo 1.27\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := sinksReached(t, dir, "./...", "./cmd/tool/..."), marked(t, dir, "// found"); !slices.Equal(got, want) {
		t.Errorf("sinks reached: %v, want %v", got, want)
	}
}

// What the fixtures of one language do not show: which names are within reach of code outside.
func TestWhatIsWithinReachOfCodeOutside(t *testing.T) {
	o := &outward{mains: map[string]bool{"m/cmd/tool": true}, apart: map[string]bool{"file:///p/bin/t.dart": true}, whole: []string{"m"}}
	for _, c := range []struct {
		id    string
		calls bool
	}{
		{"m/cmd/tool.Run", false},
		{"m/lib.Run", true}, // a main of another package says nothing of it
		{"m/lib.Run[m/cmd/tool.T]", true},
		{"m/internal/x.Run", false},
		{"m/x/internal.Run", false},
		{"m/internals.Run", true},
		{"other/internal/x.Run", true}, // a module that is not read as a whole
		{"gopkg.in/yaml.v3.Marshal", true},
		{"file:///p/bin/t.dart#run", false},
		{"package:p/p.dart#run", true}, // a main of Go says nothing of Dart
		{"package:p/src/a.dart#run", true},
	} {
		if got := o.calls(&sg.Func{ID: c.id, Exported: true}); got != c.calls {
			t.Errorf("calls(%s) = %v, want %v", c.id, got, c.calls)
		}
	}
	for file, outside := range map[string]bool{
		"bin/t.dart": true, "web/main.dart": true, "test/a_test.dart": true, "pkg/bin/x/t.dart": true,
		"lib/a.dart": false, "lib/test/a.dart": false, "a.dart": false, "bin.dart": false,
	} {
		if got := outsideLib(file); got != outside {
			t.Errorf("outsideLib(%s) = %v, want %v", file, got, outside)
		}
	}
}

// A module with code that is not in the analysis is not read as a whole.
func TestAModuleWithCodeNotReadIsNotWhole(t *testing.T) {
	fn := &sg.Func{ID: "m/internal/x.Run", Exported: true}
	for missing, prog := range map[bool]*ir.Program{
		false: {WholeModules: []string{"m"}},
		true:  {WholeModules: []string{"m"}, LoadErrors: []ir.LoadError{{Unread: true}}},
	} {
		if got := newOutward(&sg.Program{IR: prog}).calls(fn); got != missing {
			t.Errorf("code missing %v: calls = %v", missing, got)
		}
	}
}
