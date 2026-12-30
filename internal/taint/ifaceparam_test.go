package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A write through the address of an interface parameter, or through a reference asserted out of one, reaches the object
// that the caller put in it (testdata/go/cases/ifaceparam).
func TestWriteThroughInterfaceParameter(t *testing.T) {
	checkCase(t, "ifaceparam")
	// a write into what a call returned is followed to nothing, so it keeps its note; the writes above that are followed
	// have none
	res, _ := runCase(t, "ifaceparam")
	var noted []int
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported {
			noted = append(noted, u.Position.Line)
		}
	}
	src, err := os.ReadFile(filepath.Join(testutil.Testdata(), "cases/ifaceparam/ifaceparam.go"))
	if err != nil {
		t.Fatal(err)
	}
	var want []int
	for i, l := range strings.Split(string(src), "\n") {
		if strings.Contains(l, "// unfollowed: ") {
			want = append(want, i+1)
		}
	}
	slices.Sort(noted)
	if len(want) != 14 || !slices.Equal(noted, want) {
		t.Errorf("unsupported_construct at lines %v, want %v", noted, want)
	}
}
