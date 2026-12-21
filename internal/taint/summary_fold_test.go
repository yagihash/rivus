package taint

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/testutil"
)

func runFold(t *testing.T) (*Engine, *Result) {
	t.Helper()
	dir := filepath.Join(testutil.Testdata(), "..", "summaryfold")
	f, err := os.Open(filepath.Join(dir, "rules.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rs, err := model.Parse(f, "rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rules := model.Merge(rs)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	l := loadIR(t, dir, "./...")
	e := l.engine(l.sites(rules), rules, DefaultOptions())
	return e, e.Run()
}

// A function that copies every field to the same field keeps one output that keeps the shape; one that copies some, or
// moves a field, has a result of another type, or has a type that is not known by its fields, keeps one output per field. The flows are the same
// either way: a value in one field does not reach another.
func TestFoldKeepShapeFoldsOnlyAFullCopy(t *testing.T) {
	e, res := runFold(t)
	outs := map[string]int{}
	for id, sum := range byID(e) {
		outs[strings.TrimPrefix(id, "example.com/fold.")] = len(sum.Outputs)
	}
	for name, want := range map[string]int{"Copy": 1, "Chain": 1, "Partial": 2, "Moved": 3, "CopyG": 2, "ToWide": 3} {
		if outs[name] != want {
			t.Errorf("%s: %d outputs, want %d", name, outs[name], want)
		}
	}
	var got []string
	for _, f := range res.Findings {
		got = append(got, strings.TrimPrefix(f.Sink.Func, "example.com/fold."))
	}
	sort.Strings(got)
	want := []string{"ChainA_found", "CopyA_found", "GenericA_found", "MovedB_found", "PartialA_found", "WideA_found"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("findings %v, want %v", got, want)
	}
}
