package taint

import (
	"reflect"
	"testing"
)

// The views of a container are fixed: the "1/*" view is the value of a map iterator's pair, and a container that holds tuples
// (its field 1 is at "*/1") is not read as one.
func TestElemViewsAreFixed(t *testing.T) {
	root := Loc{}
	got := elemViews([]Loc{root})
	var paths []string
	for _, l := range got {
		paths = append(paths, l.Path)
	}
	want := []string{"", "/*", "/Some.0/*", "/1/*", "/[]"}
	if !reflect.DeepEqual(paths, want) {
		t.Errorf("views: got %q, want %q", paths, want)
	}
	for _, l := range got {
		if l.Path == "/*/1" || l.Path == "/*/1/*" {
			t.Errorf("the tuple field of a Vec's element is not a view: %q", l.Path)
		}
	}
}
