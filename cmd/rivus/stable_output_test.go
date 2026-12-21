package main

import (
	"bytes"
	"encoding/json"
	"slices"
)

// clockKeys are the clocks that differ between two runs of the same analysis. A clock that is 0 may be left out of
// the output, so they are dropped, not set to 0; the answers of the two ways to read a saved result are compared
// without them, and everything else stays whole.
var clockKeys = []string{"duration_ms", "dep_spent_ms", "own_spent_ms", "extractor_ms", "read_ms", "stage_ms"}

func isClock(k string) bool { return slices.Contains(clockKeys, k) }

func fixClocks(b []byte) []byte {
	var v any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return b
	}
	// more than one document (or anything after the first): dropping the clocks of the first alone would hide a
	// difference in the rest, so it is returned whole
	if dec.More() {
		return b
	}
	dropClocks(v)
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return b
	}
	return out
}

func dropClocks(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if isClock(k) {
				delete(x, k)
				continue
			}
			dropClocks(e)
		}
	case []any:
		for _, e := range x {
			dropClocks(e)
		}
	}
}
