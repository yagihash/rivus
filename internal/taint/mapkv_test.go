package taint

import (
	"strings"
	"testing"
)

// The key and the value of a map are told apart (testdata/go/cases/mapkv): the key reaches the key of a range, not
// the value read by m[k] or by a range. The value of the memos shape is still reported, because of the depth limit
// and not of the map (the comment of ArchiveValue).
func TestMapKeyAndValueApart(t *testing.T) { checkCase(t, "mapkv") }

// The finding that is left in the memos shape says that it may exist only because of the cut.
func TestMapValueFindingIsTheCut(t *testing.T) {
	res, _ := runCase(t, "mapkv")
	n := 0
	for _, f := range res.Findings {
		if !strings.HasSuffix(f.Sink.Func, "mapkv.ArchiveValue") {
			continue
		}
		n++
		cut := false
		for _, u := range f.Uncertainties {
			cut = cut || u.Kind == KindAccessPathTruncated
		}
		if !cut {
			t.Errorf("finding %s -> %s has no %s: %+v", f.Source.Func, f.Sink.Func, KindAccessPathTruncated, f.Uncertainties)
		}
	}
	if n != 1 {
		t.Fatalf("findings into ArchiveValue = %d, want 1", n)
	}
}
