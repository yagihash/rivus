package graphdb

import (
	"reflect"
	"testing"
)

// The places a closure was made are listed in the order of file, then line and column as numbers, whatever order the query gave them.
func TestSortedMadeAt(t *testing.T) {
	t.Parallel()
	raw := "b.go\x1f3\x1f1\x1ea.go\x1f10\x1f2\x1ea.go\x1f9\x1f30\x1ea.go\x1f9\x1f4"
	want := []string{"a.go:9:4", "a.go:9:30", "a.go:10:2", "b.go:3:1"}
	if got := sortedMadeAt(raw); !reflect.DeepEqual(got, want) {
		t.Errorf("sortedMadeAt = %v, want %v", got, want)
	}
	if got := sortedMadeAt(""); got != nil {
		t.Errorf("sortedMadeAt(\"\") = %v, want none", got)
	}
}
