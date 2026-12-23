package model

import (
	"strings"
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
		rs, err := Parse(strings.NewReader("ruleset: t@1\nbody_replaced_types:\n  - {type: \""+typ+"\", reason: r}\n"), "t.yaml")
		if err != nil {
			t.Fatal(err)
		}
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

func TestBodyReplacedDeclarationsOfTypesAndOwnCodeAreChecked(t *testing.T) {
	t.Parallel()
	builtin := func(src string) error { _, err := ParseBuiltin(strings.NewReader(src), "t"); return err }
	outside := func(src string) error { _, err := Parse(strings.NewReader(src), "t.yaml"); return err }
	const pack = "ruleset: t@1\npack: {name: x, lang: go, dependencies: [example.com/m]}\n"
	for _, c := range []struct {
		name  string
		parse func(string) error
		src   string
		want  string
	}{
		{"own_code of a package in a pack", outside, pack + "body_replaced_packages:\n  - {package: example.com/m, own_code: true, reason: r}\n", "own_code is for the rule files of the user only"},
		{"own_code of a type in a pack", outside, pack + "body_replaced_types:\n  - {type: example.com/m.T, own_code: true, reason: r}\n", "own_code is for the rule files of the user only"},
		{"own_code in the built-in rules", builtin, "ruleset: t@1\nbody_replaced_types:\n  - {type: example.com/m.T, own_code: true, reason: r}\n", "own_code is for the rule files of the user only"},
		{"no reason", outside, "ruleset: t@1\nbody_replaced_types:\n  - {type: example.com/m.T}\n", "reason is required"},
		{"twice", outside, "ruleset: t@1\nbody_replaced_types:\n  - {type: a-b::T, reason: r}\n  - {type: a_b::T, reason: r}\n", "declared twice"},
		{"a pointer", outside, "ruleset: t@1\nbody_replaced_types:\n  - {type: \"*example.com/m.T\", reason: r}\n", "not the name of a type"},
		{"a package", outside, "ruleset: t@1\nbody_replaced_types:\n  - {type: example.com/m, reason: r}\n", "not the name of a type"},
		{"type arguments", outside, "ruleset: t@1\nbody_replaced_types:\n  - {type: \"example.com/m.T[int]\", reason: r}\n", "not the name of a type"},
	} {
		if err := c.parse(c.src); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
	if err := outside(pack + "body_replaced_types:\n  - {type: example.com/m.T, reason: r}\n"); err != nil {
		t.Errorf("a pack may declare a type of its dependency: %v", err)
	}
}
