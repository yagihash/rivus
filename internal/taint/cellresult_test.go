package taint

import "testing"

// A model that writes to a cell of the result (`to: "result[]"`, `to: "result[k]"`) puts the cells of a copied map where they
// were: the keys stay keys and the values stay values (testdata/go/cases/cellresult).
func TestModelWritesToCellOfResult(t *testing.T) { checkCase(t, "cellresult") }
