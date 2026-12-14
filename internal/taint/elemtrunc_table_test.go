package taint

import (
	"strings"
	"testing"
)

func TestElemTruncTable(t *testing.T) {
	tests := []struct {
		name      string
		p         string
		k         int
		want      string
		truncated bool
	}{
		{"elem steps at the end are free", "/a/b/*/[]", 2, "/a/b/*/[]", false},
		{"elem steps at the start are free", "/*/[]/a/b", 2, "/*/[]/a/b", false},
		{"cut after k counting steps, elem steps before it kept", "/*/a/[]/b/c", 2, "/*/a/[]/b", true},
		{"elem steps beyond maxElemSegs count", "/*/*/*/*", 0, "/*/*/*", true},
		{"mixed elem steps beyond maxElemSegs", "/*/[]/*/[]/a", 0, "/*/[]/*", true},
		{"within maxElems and k: not cut", "/*/*/*/a", 1, "/*/*/*/a", false},
		{"a field past k after elem steps", "/*/*/*/a/b", 1, "/*/*/*/a", true},
	}
	for _, tc := range tests {
		got, cut := elemTrunc(tc.p, tc.k, maxElemSegs)
		if got != tc.want || cut != tc.truncated {
			t.Errorf("%s: elemTrunc(%q, %d, %d) = %q, %v; want %q, %v", tc.name, tc.p, tc.k, maxElemSegs, got, cut, tc.want, tc.truncated)
		}
	}
}

func TestCapModsTable(t *testing.T) {
	mods := func(n int) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = string(rune('a' + i))
		}
		return strings.Join(parts, ";")
	}
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"maxOps-1 separators", mods(maxOps), mods(maxOps)},
		{"maxOps separators: cut to maxOps ops", mods(maxOps + 1), mods(maxOps)},
		{"more: cut to maxOps ops", mods(maxOps + 3), mods(maxOps)},
		{"fewer than maxOps-1 separators", mods(2), mods(2)},
	}
	for _, tc := range tests {
		if got := capMods(tc.in); got != tc.want {
			t.Errorf("%s: capMods(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}
