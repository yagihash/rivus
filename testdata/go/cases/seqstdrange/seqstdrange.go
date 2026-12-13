// Package seqstdrange: the iterator of maps.Keys read by a range statement of the project (seqstd has none). The body of
// the range is the yield that the closure of maps.Keys calls. The flow is found (seqstd_test.go).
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
