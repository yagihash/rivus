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

// maps.Keys and maps.Values give an iterator that a range reads: the standard library calls the body, and no model row
// can carry the map to it. The flow is missed, and the call says so (unmodeled_library_call), not in silence.
func TestMapsIteratorsAreNoted(t *testing.T) {
	res, _ := runCase(t, "mapkv")
	noted := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnmodeledLibraryCall && (strings.HasSuffix(u.Func, "mapkv.MapsKeys") || strings.HasSuffix(u.Func, "mapkv.MapsValues")) {
			noted[u.Func] = true
		}
	}
	if len(noted) != 2 {
		t.Errorf("want an unmodeled_library_call in MapsKeys and in MapsValues, got %v", noted)
	}
}
