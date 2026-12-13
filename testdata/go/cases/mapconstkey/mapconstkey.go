// Package mapconstkey: the value of a map under a constant key (a string or an integer literal) is a cell of its own, in a map
// that the function makes and in one that it is given, copied or hands on. A write under another key does not reach the read; a
// write under a key that is not a constant, and a read of any key, do (internal/taint/mapkeycells.go).
package mapconstkey

import (
	"maps"

	"example.com/cases/lib"
)

var dyn = "j"

// Another key than the one that holds the source: no flow.
func OtherKey() {
	m := map[string]string{"k": lib.Source(), "j": "v"}
	lib.Sink(m["j"]) // @sink(none)
}

// The same key: a flow.
func SameKey() {
	m := map[string]string{"k": lib.Source(), "j": "v"} // @source(same)
	lib.Sink(m["k"])                                    // @sink(same)
}

// A copy by maps.Clone keeps the keys apart.
func CloneOtherKey() {
	m := map[string]string{"k": lib.Source(), "j": "v"}
	c := maps.Clone(m)
	lib.Sink(c["j"]) // @sink(none)
}

func CloneSameKey() {
	m := map[string]string{"k": lib.Source(), "j": "v"} // @source(clone)
	c := maps.Clone(m)
	lib.Sink(c["k"]) // @sink(clone)
}

// A write under a key that is not a constant may be a write under "j".
func DynamicWrite() {
	m := map[string]string{"j": "v"}
	m[dyn] = lib.Source() // @source(dynw)
	lib.Sink(m["j"])      // @sink(dynw)
}

// A read under a key that is not a constant may be a read of "k".
func DynamicRead() {
	m := map[string]string{"k": lib.Source()} // @source(dynr)
	lib.Sink(m[dyn])                          // @sink(dynr)
}

// A range reads every key.
func Range() {
	m := map[string]string{"k": lib.Source()} // @source(rng)
	for _, v := range m {
		lib.Sink(v) // @sink(rng)
	}
}

func fillJ(m map[string]string) { m["j"] = lib.Source() } // @source(callee)

// A callee that writes under a constant key: the read of that key finds it, the read of another does not.
func CalleeWrites() {
	m := map[string]string{}
	fillJ(m)
	lib.Sink(m["j"]) // @sink(callee)
	lib.Sink(m["k"]) // @sink(none)
}

func readJ(m map[string]string) string { return m["j"] }

// A callee that reads under a constant key.
func CalleeReads() {
	m := map[string]string{"k": lib.Source(), "j": "v"}
	lib.Sink(readJ(m)) // @sink(none)
}

func CalleeReadsSame() {
	m := map[string]string{"j": lib.Source()} // @source(creads)
	lib.Sink(readJ(m))                        // @sink(creads)
}

// Integer keys: the same.
func IntKeys(m map[int]string) {
	m[100] = lib.Source() // @source(intk)
	lib.Sink(m[100])      // @sink(intk)
	lib.Sink(m[101])      // @sink(none)
}
