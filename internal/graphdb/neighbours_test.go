package graphdb

import (
	"reflect"
	"slices"
	"testing"
)

// The edges a function gets do not depend on the functions asked with it, also when it is named twice and when its names fall in
// two slices of ReadAhead.
func TestNeighboursOfSeveralFunctionsAreThoseOfEachAlone(t *testing.T) {
	path, _ := callsFixture(t)
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	// ids that no function has fill the first slice, so that the second one names the functions again
	ids := []int64{3, 2, 1}
	for i := range ReadAhead {
		ids = append(ids, int64(1000+i))
	}
	ids = append(ids, 1, 2, 3)
	f := AllEdges
	f.Refs = true
	edges := 0
	for name, read := range map[string]func([]int64, EdgeFilter) (map[int64][]Edge, error){"out": d.OutEdges, "in": d.InEdges} {
		all, err := read(ids, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range slices.Compact(slices.Sorted(slices.Values(ids))) {
			one, err := read([]int64{id}, f)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(all[id], one[id]) {
				t.Errorf("%s %d: %+v, alone %+v", name, id, all[id], one[id])
			}
			edges += len(one[id])
		}
	}
	if edges == 0 {
		t.Fatal("the fixture has no edge")
	}
}
