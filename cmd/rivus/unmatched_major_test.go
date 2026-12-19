package main

import "testing"

// A `/v*` row meets the names of a Go module of a major (`/v2` and up) and no other: not the module without a major in its path,
// nor v0 or v1, which have none, nor a path that only starts with a v (`/vault`). Go module paths, as the analysis names them.
func TestUnmatchedMajorWildcardGoModulePaths(t *testing.T) {
	t.Parallel()
	n := progNames{
		syms: map[string]bool{
			"example.com/dep/v2.Run":      true,
			"example.com/dep/v93/sub.Run": true,
			"example.com/plain.Run":       true,
			"example.com/vault/v1.Run":    true,
		},
		types: map[string]bool{"example.com/dep/v3.Req": true},
	}
	for _, c := range []struct {
		sym  string
		want bool
	}{
		{"example.com/dep/v*.Run", true},
		{"example.com/dep/v*/sub.Run", true},
		{"example.com/plain/v*.Run", false},
		{"example.com/vault/v*.Run", false},
		{"example.com/dep/v*.Missing", false},
		{"example.com/dep/v2.Run", true},
	} {
		if got := n.hasSymbol(c.sym); got != c.want {
			t.Errorf("hasSymbol(%q) = %v, want %v", c.sym, got, c.want)
		}
	}
	if !n.hasType("*example.com/dep/v*.Req") || n.hasType("example.com/plain/v*.Req") {
		t.Errorf("hasType: /v* meets the type of a v3 module and not a module without a major")
	}
}
