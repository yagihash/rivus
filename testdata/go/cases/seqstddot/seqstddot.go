// Package seqstddot: seqstd with the key of the map a type of a package whose path has a dot in it
// (example.com/cases/cases/seqstddot/dot.v1.Key). slices.Sorted[K] and maps.Keys[M, K, V] are instances named after that
// path, and the closure of maps.Keys is still a closure of the standard library that carries its map (capcells.go:
// isGoStdFunc). Read with the dependencies (internal/taint/seqstd_test.go: TestStdSeqReadWithDottedPackagePath).
package seqstddot

import (
	"maps"
	"slices"

	"example.com/cases/cases/seqstddot/dot.v1"
	"example.com/cases/lib"
)

func SortedKeys() {
	s := lib.Source() // @source(dotkeys)
	m := map[key.Key]string{key.Key(s): "v"}
	ks := slices.Sorted(maps.Keys(m))
	lib.Sink(string(ks[0])) // @sink(dotkeys)
}

// The value is the source and the key is read: no flow.
func SortedKeysOfValue() {
	s := lib.Source()
	m := map[key.Key]string{"k": s}
	ks := slices.Sorted(maps.Keys(m))
	lib.Sink(string(ks[0])) // @sink(none)
}
