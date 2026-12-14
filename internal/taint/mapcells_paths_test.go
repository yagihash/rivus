package taint

import "testing"

func TestFieldsAndDerefsOnly(t *testing.T) {
	for path, want := range map[string]bool{
		"":          true,
		"/*":        true,
		"/a":        true,
		"/a/*/b":    true,
		"/*/*":      true,
		"/[]":       false,
		"/[k]":      false,
		"/a/[]/b":   false,
		"/*/[0]":    false,
		"/a.b":      false,
		"/cap:x":    false,
		"/a/Some.0": false,
		"//":        false,
		"/a/":       false,
	} {
		if got := fieldsAndDerefsOnly(path); got != want {
			t.Errorf("fieldsAndDerefsOnly(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestSameCellModuloDeref(t *testing.T) {
	for _, c := range []struct {
		name      string
		sameParam bool
		in, out   string
		want      bool
	}{
		{"same path", true, "/a/b", "/a/b", true},
		{"both empty", true, "", "", true},
		{"deref only in the out", true, "", "/*", true},
		{"deref only in the in", true, "/a/*/b", "/a/b", true},
		{"elements below a deref", true, "/[]", "/*/[]", true},
		{"same element", true, "/[0]", "/[0]", true},
		{"another element", true, "/[0]", "/[1]", false},
		{"another field", true, "/a", "/b", false},
		{"a step more", true, "/a", "/a/b", false},
		{"not the same parameter", false, "/a/b", "/a/b", false},
		{"not the same parameter, empty", false, "", "", false},
	} {
		if got := sameCellModuloDeref(c.sameParam, c.in, c.out); got != c.want {
			t.Errorf("%s: sameCellModuloDeref(%v, %q, %q) = %v, want %v", c.name, c.sameParam, c.in, c.out, got, c.want)
		}
	}
}
