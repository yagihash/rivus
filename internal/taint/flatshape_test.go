package taint

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

var fpAnnot = regexp.MustCompile(`//\s*@fp\(([A-Za-z0-9_-]+)\)`)

// TestFlatShapeFalsePositives records what a summary that does not keep the shape of a copied record gets wrong today
// (testdata/go/cases/flatshape): the sink lines marked @fp are reported though the field they read is not tainted. The
// other sources and sinks are the flows that must be found and the sinks that must stay quiet. The case fails both
// ways: a @fp line that is no longer reported is an improvement, and its mark is to be removed.
func TestFlatShapeFalsePositives(t *testing.T) {
	t.Parallel()
	res, _ := runCase(t, "flatshape")
	exp := readExpectations(t, "cases/flatshape")
	want := exp.pairs()
	fps := map[string][]line{}
	f, err := os.Open(filepath.Join(testutil.Testdata(), "cases/flatshape/flatshape.go"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		if m := fpAnnot.FindStringSubmatch(sc.Text()); m != nil {
			fps[m[1]] = append(fps[m[1]], line{"cases/flatshape/flatshape.go", n})
		}
	}
	wantFP := map[string]bool{}
	for tag, sinks := range fps {
		for _, s := range exp.sources[tag] {
			for _, k := range sinks {
				wantFP[pairKey(s, k)] = true
			}
		}
	}
	got := map[string]bool{}
	for _, fd := range res.Findings {
		got[pairKey(line{fd.Source.Position.File, fd.Source.Position.Line}, line{fd.Sink.Position.File, fd.Sink.Position.Line})] = true
	}
	var problems []string
	for k := range want {
		if !got[k] {
			problems = append(problems, "missing: "+k)
		}
	}
	for k := range wantFP {
		if !got[k] {
			problems = append(problems, "fixed (remove @fp): "+k)
		}
	}
	for k := range got {
		if !want[k] && !wantFP[k] {
			problems = append(problems, "unexpected: "+k)
		}
	}
	sort.Strings(problems)
	for _, p := range problems {
		t.Error(p)
	}
}
