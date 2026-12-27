package model

import (
	"testing"
)

func TestArgEntryCondValues(t *testing.T) {
	t.Parallel()
	c := &ArgEntryCond{Key: "content-type", IgnoreCase: true, MediaType: true,
		Values: []string{"application/json", "*+json", "text/plain"}}
	for v, want := range map[string]bool{
		"application/json":                true,
		"Application/JSON; charset=utf-8": true,
		" text/plain ;charset=x":          true,
		"application/problem+json":        true,
		"+json":                           false, // the suffix alone is not a type
		"text/html":                       false,
		"text/html; charset=utf-8":        false,
		"application/json-seq":            false,
		"":                                false,
	} {
		if got := c.ValueMatches(v); got != want {
			t.Errorf("ValueMatches(%q) = %v, want %v", v, got, want)
		}
	}
	if !c.KeyMatches("Content-Type") || c.KeyMatches("Content-Length") {
		t.Error("the key is compared without regard to case, and only that key")
	}
	if (&ArgEntryCond{Key: "k"}).KeyMatches("K") {
		t.Error("without ignore_case the key is compared as it is")
	}
}
