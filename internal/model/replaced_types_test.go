package model

import (
	"testing"
)

// A declaration of a type takes the functions that the type declares (and the closures in them), whatever the receiver,
// and nothing that only starts with the same letters.
func TestBodyReplacedTypeMatchesTheFunctionsOfTheTypeOnly(t *testing.T) {
	t.Parallel()
	for typ, c := range map[string]struct{ in, out []string }{
		"example.com/a.T": {
			in:  []string{"(example.com/a.T).M", "(*example.com/a.T).M", "(*example.com/a.T).M$1", "(*example.com/a.T[pkg.U[int]]).M"},
			out: []string{"(*example.com/a.TX).M", "example.com/a.T", "example.com/a.f", "(example.com/b.T).M"},
		},
		"package:p/f.dart#C": {
			in:  []string{"package:p/f.dart#C.new", "package:p/f.dart#C.m", "package:p/f.dart#C.named$1", "package:p/f.dart#C.s="},
			out: []string{"package:p/f.dart#CX.m", "package:p/f.dart#C", "package:p/g.dart#C.m"},
		},
		"my-crate::m::C": {
			in:  []string{"my_crate::m::C::inh", "my_crate::m::C::<T>::inh", "my_crate::m::C::inh::{closure#0}", "<my_crate::m::C as my_crate::m::Tr>::t", "<&'a mut my_crate::m::C<T> as my_crate::m::Tr>::t"},
			out: []string{"my_crate::m::C", "my_crate::m::CX::inh", "<my_crate::m::CX as my_crate::m::Tr>::t", "<other::X as my_crate::m::C>::t", "my_crate::m::f"},
		},
	} {
		rs := built(t, "t.yaml", RuleSet{Name: "t@1", BodyReplacedTypes: []BodyReplacedType{{Type: typ, Reason: "r"}}})
		d := Merge(rs).DeclaredTypes[0]
		for _, name := range c.in {
			if !d.Matches(name) {
				t.Errorf("%s does not match %s", typ, name)
			}
		}
		for _, name := range c.out {
			if d.Matches(name) {
				t.Errorf("%s matches %s", typ, name)
			}
		}
	}
}
