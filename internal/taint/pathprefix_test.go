package taint

import "testing"

func TestPathHasPrefixBoundaries(t *testing.T) {
	for _, c := range []struct {
		p, prefix string
		want      bool
	}{
		{"/a", "/a", true},
		{"/a/b", "/a", true},
		{"/ab", "/a", false},
		{"/a", "/a/b", false},
		{"/a", "", true},
		{"", "", true},
		{"", "/a", false},
		{"/a/", "/a", true},
		{"/b/a", "/a", false},
	} {
		if got := pathHasPrefix(c.p, c.prefix); got != c.want {
			t.Errorf("pathHasPrefix(%q, %q) = %v, want %v", c.p, c.prefix, got, c.want)
		}
	}
}
