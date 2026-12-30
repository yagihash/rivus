// An element that a function reads and hands back keeps its fields apart: by a key, and by a range.
package flatshape

import "example.com/cases/lib"

func byKey(m map[string]Entry) Entry { return m["a"] }

func byRange(m map[string]Entry, key string) Entry {
	for k, v := range m {
		if k == key {
			return v
		}
	}
	return Entry{}
}

func overlay(m map[string]Entry) map[string]Entry {
	out := map[string]Entry{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func byCommaOk(m map[string]Entry) Entry {
	v, ok := m["a"]
	if ok {
		return v
	}
	return Entry{}
}

func table() map[string]Entry { return map[string]Entry{"a": {A: lib.Source(), B: "x"}} } // @source(table)

// byKeyF and the other F functions read the field that was tainted, byKeyC and the other C functions the other one.
func byKeyF()     { lib.Sink(byKey(table()).A) }        // @sink(table)
func byKeyC()     { lib.Sink(byKey(table()).B) }        // @sink(none)
func byRangeF()   { lib.Sink(byRange(table(), "a").A) } // @sink(table)
func byRangeC()   { lib.Sink(byRange(table(), "a").B) } // @sink(none)
func overlayF()   { lib.Sink(overlay(table())["a"].A) } // @sink(table)
func overlayC()   { lib.Sink(overlay(table())["a"].B) } // @sink(none)
func byCommaOkF() { lib.Sink(byCommaOk(table()).A) }    // @sink(table)
func byCommaOkC() { lib.Sink(byCommaOk(table()).B) }    // @sink(none)
