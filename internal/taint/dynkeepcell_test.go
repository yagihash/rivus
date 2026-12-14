package taint

import "testing"

// The two sides of maxDynamicKeepCell: a cell of 16 elements keeps the shape of the record through the call of an interface method,
// a cell of 17 does not (testdata/go/cases/dynkeepcell).
func TestDynamicKeepCellThreshold(t *testing.T) { checkCase(t, "dynkeepcell") }
