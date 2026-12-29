package goir

import "testing"

// The table of functions that call an argument is read from the built-in model; a failure to read it must be loud
// (stdFuncTable panics), not an empty table.
func TestLoadStdFuncRows(t *testing.T) {
	t.Parallel()
	rows, err := loadStdFuncRows()
	if err != nil {
		t.Fatal(err)
	}
	if got := rows["sort.Slice"]; len(got) != 1 || got[0] != 1 {
		t.Errorf("sort.Slice rows = %v, want [1]", got)
	}
	if idx, ok := stdFuncTable()["slices.BinarySearchFunc"]; !ok || len(idx) != 1 || idx[0] != 2 {
		t.Errorf("stdFuncTable(slices.BinarySearchFunc) = %v, %v", idx, ok)
	}
}
