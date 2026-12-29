package model

import "testing"

func TestTypeCovers(t *testing.T) {
	for _, c := range []struct {
		typ, name string
		want      bool
	}{
		{"p.T", "(p.T).M", true},
		{"p.T", "(*p.T[int]).M", true},
		{"p.T", "(p.TT).M", false},
		{"package:p/f.dart#C", "package:p/f.dart#C.m", true},
		{"package:p/f.dart#C", "package:p/f.dart#D.m", false},
		{"a-b::T", "a_b::T::m", true},
		{"a-b::T", "<a_b::T as c::Tr>::m", true},
		{"a-b::T", "a_b::U::m", false},
	} {
		if got := TypeCovers(c.typ, c.name); got != c.want {
			t.Errorf("TypeCovers(%q, %q) = %v, want %v", c.typ, c.name, got, c.want)
		}
	}
}
