package main

import "regexp"

// clockField matches the clocks that differ between two runs of the same analysis; the answers of the
// two ways to read a saved result are compared with them fixed, and everything else stays whole.
var clockField = regexp.MustCompile(`"(duration_ms|dep_spent_ms|own_spent_ms|extractor_ms|read_ms)": *\d+`)

func fixClocks(b []byte) []byte {
	return clockField.ReplaceAll(b, []byte(`"$1": 0`))
}
