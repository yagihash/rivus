// Package seqstdrange: the iterator of maps.Keys read by a range statement of the project (seqstd has none). The body of
// the range is the yield that the closure of maps.Keys calls, and a range of the project makes the closure reached, with
// the capture_unbound note of the closure that the standard library made (seqstd_test.go).
package seqstdrange

import (
	"maps"

	"example.com/cases/lib"
)

func RangeKeys() {
	s := lib.Source() // @source(rangekeys)
	m := map[string]string{s: "v"}
	for k := range maps.Keys(m) {
		lib.Sink(k) // @sink(rangekeys)
	}
}
