package taint

import "testing"

// A map that a function gives on whole (`return m`, or a closure that captured it) keeps its keys and its values apart: what
// is written to a value is not read as a key and the other way round (testdata/go/cases/mapthru).
func TestMapThroughFunctionKeepsKeysAndValuesApart(t *testing.T) {
	got := sinkLines(runCaseDeps(t, "mapthru"))
	for _, name := range []string{"KeyRangeKey", "ValueRangeValue", "ClosureKeyKey$1", "ClosureValueValue$1", "FieldThroughInterface", "FieldThroughBytes"} {
		if got[name] != 1 {
			t.Errorf("findings into %s = %d, want 1", name, got[name])
		}
	}
	for _, name := range []string{"ValueRangeKey", "KeyRangeValue", "ClosureValueKey$1", "ClosureValueKey", "ClosureKeyValue$1", "ClosureKeyValue", "FieldThroughInterfaceOther", "FieldThroughBytesOther"} {
		if got[name] != 0 {
			t.Errorf("findings into %s = %d, want 0 (a key read of a value, or a value read of a key)", name, got[name])
		}
	}
}
