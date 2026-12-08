package taint

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/testutil"
)

// The candidates of the calls of function values in testdata/go/cases/calleeelem are the functions that its @calls(...)
// comment lists, and no other: an element read by a constant index has the functions written to that element (not every
// element of the array), the yield of a range-over-func iterator has the body of the range statement that runs it (not the
// body of another one of the same type), and the forms that cannot be narrowed keep the candidates of the call graph.
func TestCandidatesOfElementsAndYield(t *testing.T) {
	checkValueCandidates(t, "calleeelem")
}

// checkValueCandidates checks that each call of a function value in testdata/go/cases/<name>/<name>.go whose line has a
// comment @calls(...) has the functions it lists as candidates, and no other.
func checkValueCandidates(t *testing.T, name string) {
	t.Helper()
	dir := filepath.Join(testutil.Testdata(), "cases", name)
	src, err := os.ReadFile(filepath.Join(dir, name+".go"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{}
	mark := regexp.MustCompile(`// @calls\(([^)]*)\)`)
	for i, line := range strings.Split(string(src), "\n") {
		if m := mark.FindStringSubmatch(line); m != nil {
			names := strings.Split(m[1], ",")
			sort.Strings(names)
			want[i+1] = strings.Join(names, ",")
		}
	}
	prog := loadIR(t, testutil.Testdata(), "./cases/"+name+"/...")
	got := map[int]string{}
	for _, fn := range prog.sg.Funcs {
		if !strings.HasSuffix(filepath.ToSlash(fn.Pos.File), "cases/"+name+"/"+name+".go") {
			continue
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeValue || want[in.Pos.Line] == "" {
					continue
				}
				var names []string
				for _, id := range in.Candidates {
					s := string(id)
					names = append(names, s[strings.LastIndex(s, ".")+1:])
				}
				sort.Strings(names)
				got[in.Pos.Line] = strings.Join(names, ",")
			}
		}
	}
	for line, w := range want {
		if got[line] != w {
			t.Errorf("%s.go:%d: the candidates are %q, want %q", name, line, got[line], w)
		}
	}
}
