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
	dir := filepath.Join(testutil.Testdata(), "cases", "calleeelem")
	src, err := os.ReadFile(filepath.Join(dir, "calleeelem.go"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{}
	mark := regexp.MustCompile(`// @calls\(([^)]*)\)`)
	for i, line := range strings.Split(string(src), "\n") {
		if m := mark.FindStringSubmatch(line); m != nil {
			want[i+1] = m[1]
		}
	}
	prog := loadIR(t, testutil.Testdata(), "./cases/calleeelem/...")
	got := map[int]string{}
	for _, fn := range prog.sg.Funcs {
		if !strings.HasSuffix(filepath.ToSlash(fn.Pos.File), "cases/calleeelem/calleeelem.go") {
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
			t.Errorf("calleeelem.go:%d: the candidates are %q, want %q", line, got[line], w)
		}
	}
}
