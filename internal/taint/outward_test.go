package taint

import (
	"bufio"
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
	var found, internal []string
	for _, file := range []string{"lib.go", "internal/run/run.go", "cmd/tool/main.go"} {
		f, err := os.Open(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for n := 1; sc.Scan(); n++ {
			at := file + ":" + strconv.Itoa(n)
			switch line := sc.Text(); {
			case strings.Contains(line, "// found"):
				found = append(found, at)
			case strings.Contains(line, "// unreached in a whole module"):
				internal = append(internal, at)
			}
		}
	}
	rules := testutil.Layered(t, nil)
	for _, c := range []struct {
		name     string
		patterns []string
		want     []string
	}{
		{"the whole module", []string{"./..."}, found},
		{"some of its packages", []string{".", "./cmd/...", "./internal/..."}, append(slices.Clone(found), internal...)},
	} {
		t.Run(c.name, func(t *testing.T) {
			prog := loadIR(t, dir, c.patterns...)
			rules.Expand(prog.gossa, 0)
			var got []string
			for _, f := range prog.engine(prog.sites(rules), rules, DefaultOptions()).Run().Findings {
				got = append(got, f.Sink.Position.File+":"+strconv.Itoa(f.Sink.Position.Line))
			}
			slices.Sort(got)
			want := slices.Sorted(slices.Values(c.want))
			if got = slices.Compact(got); !slices.Equal(got, want) {
				t.Errorf("sinks reached: %v, want %v", got, want)
			}
		})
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
