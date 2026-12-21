package main

import (
	"bytes"
	"encoding/json"
)

// clockFields are the clocks that differ between two runs of the same analysis. A clock that is 0 may be left out of
// the output, so they are dropped, not set to 0; the answers of the two ways to read a saved result are compared
// without them, and everything else stays whole.
var clockFields = map[string]bool{"duration_ms": true, "dep_spent_ms": true, "own_spent_ms": true, "extractor_ms": true, "read_ms": true}

func fixClocks(b []byte) []byte {
	var v any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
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
			if clockFields[k] {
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
