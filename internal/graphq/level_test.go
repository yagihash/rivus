package graphq

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
)

// The functions read together with the one popped are those of its cost that were neither visited nor read: the ones that were
// take no place in the slice, or a cost of more than graphdb.ReadAhead functions would be read a few at a time.
func TestLevelTakesNoPlaceForWhatWasRead(t *testing.T) {
	d := direction{got: map[int64][]graphdb.Edge{}, ahead: map[int64]neighbourRows{}}
	dist := map[int64]int{}
	var h pq
	add := func(id int64, cost int) {
		dist[id] = cost
		h.push(pqItem{cost, id})
	}
	const read = graphdb.ReadAhead
	for id := range int64(read) {
		add(id, 1)
		if id%2 == 0 {
			d.got[id] = nil
		} else {
			d.ahead[id] = neighbourRows{}
		}
	}
	add(1000, 1)
	add(1001, 1)
	add(1002, 2) // dearer: not of this level
	add(1003, 1)
	dist[1003] = 0 // a stale entry: the function was reached more cheaply since
	got := h.level(pqItem{1, 999}, dist, &d)
	slices.Sort(got)
	if want := []int64{999, 1000, 1001}; !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
	// no more than a slice is taken
	for id := int64(2000); id < 2000+2*read; id++ {
		add(id, 1)
	}
	if got := h.level(pqItem{1, 999}, dist, &d); len(got) != read {
		t.Errorf("%d functions, want %d", len(got), read)
	}
}
