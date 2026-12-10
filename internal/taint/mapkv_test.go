package taint

import (
	"strings"
	"testing"
)

// The key and the value of a map are told apart (testdata/go/cases/mapkv): the key reaches the key of a range, not
// the value read by m[k] or by a range. The value of the memos shape is still reported, because of the depth limit
// and not of the map (the comment of ArchiveValue).
func TestMapKeyAndValueApart(t *testing.T) { checkCase(t, "mapkv") }

// The finding that is left in the memos shape is not a certain one: it carries the uncertainties of what it goes
// through (the elements of the container, a library call with no model). The depth limit no longer cuts the path: the
// "*" and "[]" steps do not count in it (pathTruncFree).
func TestMapValueFindingIsUncertain(t *testing.T) {
	res, _ := runCase(t, "mapkv")
	n := 0
	for _, f := range res.Findings {
		if !strings.HasSuffix(f.Sink.Func, "mapkv.ArchiveValue") {
			continue
		}
		n++
		kinds := map[string]bool{}
		for _, u := range f.Uncertainties {
			kinds[u.Kind] = true
		}
		if !kinds[KindContainerImprecision] || !kinds[KindUnmodeledLibraryCall] {
			t.Errorf("finding %s -> %s: uncertainties %v, want the container elements and the unmodeled call", f.Source.Func, f.Sink.Func, kinds)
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
