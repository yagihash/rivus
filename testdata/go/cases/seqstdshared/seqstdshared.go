// Package seqstdshared: two functions of the project each range over maps.Keys. The closure of maps.Keys is one body shared
// by both, so a flow that one map takes must not be told as a flow into the sink of the other function (seqstd_test.go).
package seqstdshared

import (
	"maps"

	"example.com/cases/lib"
)

func Tainted() {
	s := lib.Source() // @source(shared)
	m := map[string]string{s: "v"}
	for k := range maps.Keys(m) {
		lib.Sink(k) // @sink(shared)
	}
}

func Clean() {
	m := map[string]string{"a": "v"}
	for k := range maps.Keys(m) {
		lib.Sink(k) // @sink(none)
	}
}
