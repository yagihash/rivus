package taint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A store that writes a copy of what a parameter points to back there does not overwrite what the caller held, and a store of another
// value does (testdata/go/cases/selfcopy).
func TestStoreOfACopyIsNoOverwrite(t *testing.T) { checkCase(t, "selfcopy") }

// The findings of selfcopy whose sink is on a line marked @noted are those that say that whether the part read was overwritten is not
// told, and no others do.
func TestStoreOfACopyNotesWhatItCannotTell(t *testing.T) {
	res, _ := runCaseRules(t, "selfcopy", testutil.Rules(t))
	src, err := os.ReadFile("../../testdata/go/cases/selfcopy/selfcopy.go")
	if err != nil {
		t.Fatal(err)
	}
	var want, got []int
	for i, l := range strings.Split(string(src), "\n") {
		if strings.Contains(l, " @noted") {
			want = append(want, i+1)
		}
	}
	for _, f := range res.Findings {
		if hasKind(f.Uncertainties, KindOverwriteUnresolved) {
			got = append(got, f.Sink.Position.Line)
		}
	}
	slices.Sort(got)
	if !slices.Equal(want, slices.Compact(got)) {
		t.Errorf("sink lines with %s: got %v, want %v", KindOverwriteUnresolved, got, want)
	}
}
