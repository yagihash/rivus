// Package seqstd: an iter.Seq made by one function of the standard library (maps.Keys, maps.Values) and read by another
// one (slices.Sorted, slices.Collect) in its own code, which calls it as seq(yield). The shapes are the ones of the
// fixtures of rivus-bench's stdlib/go/collections (maps_ks_a, maps_values_val, mvw_collect_values_ptr, and the controls
// maps_ks_b, maps_values_key). The package has no range over such an iterator on purpose: see seqstdrange.
//
// The closure of maps.Keys is made in the standard library, which is read as a dependency. It carries what it captured
// like a closure of the project (internal/taint/capcells.go: capCellsOn), so the call seq(yield) in slices.AppendSeq
// binds the map. Only a run that reads the dependencies shows it (seqstd_test.go).
//
// CollectValuesPtr is another cause: it stays missed (the write through an element that slices.Collect gives back does
// not reach the value of the map; the cause is not settled).
package seqstd

import (
	"maps"
	"slices"

	"example.com/cases/lib"
)

func SortedKeys() {
	s := lib.Source() // @source(sortedkeys)
	m := map[string]string{s: "v"}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	lib.Sink(r) // @sink(sortedkeys)
}

func SortedValues() {
	s := lib.Source() // @source(sortedvalues)
	m := map[string]string{"k": s}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	lib.Sink(r) // @sink(sortedvalues)
}

func CollectValuesPtr() {
	s := lib.Source() // @source(collectptr)
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	sq := maps.Values(m)
	vs := slices.Collect(sq)
	vs[0].f = s
	r := m["k"].f
	lib.Sink(r) // @sink(collectptr)
}

// The key is read and the value is the source: no flow in truth (the controls maps_ks_b and maps_values_key). The key and the
// value of a map are mixed where the map goes through a function (a summary), so these are false positives with the notes of
// the container elements (TestStdSeqControlsAreKnownFalsePositives).
func SortedKeysOfValue() {
	s := lib.Source()
	m := map[string]string{"k": s}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	lib.Sink(r) // @sink(none)
}

func SortedValuesOfKey() {
	s := lib.Source()
	m := map[string]string{s: "v"}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	lib.Sink(r) // @sink(none)
}
