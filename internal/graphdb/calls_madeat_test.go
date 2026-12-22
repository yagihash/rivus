package graphdb

import (
	"reflect"
	"testing"
)

// The places a closure was made are listed in the order of file, then line and column as numbers, whatever order the query gave them,
// and a path keeps every character it has.
func TestSortedMadeAt(t *testing.T) {
	t.Parallel()
	raw := `[{"path":"b.go","line":3,"col":1},{"path":"a.go","line":10,"col":2},{"path":"a.go","line":9,"col":30},` +
		`{"path":"a.go","line":9,"col":4},{"path":"c\u001f\u001e.go","line":1,"col":1}]`
	want := []string{"a.go:9:4", "a.go:9:30", "a.go:10:2", "b.go:3:1", "c\x1f\x1e.go:1:1"}
	if got, err := sortedMadeAt(raw); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("sortedMadeAt = %q, %v, want %q", got, err, want)
	}
	if got, err := sortedMadeAt("[]"); got != nil || err != nil {
		t.Errorf("sortedMadeAt([]) = %v, %v, want none", got, err)
	}
}

// A place that cannot be read is an error: it is not left out, and a line that is not a number is not 0.
func TestSortedMadeAtUnreadable(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{``, `[{"path":"a.go","line":"x","col":1}]`, `[{"path":"a.go","line":1.5,"col":1}]`} {
		if got, err := sortedMadeAt(raw); err == nil {
			t.Errorf("sortedMadeAt(%q) = %v, want an error", raw, got)
		}
	}
}
