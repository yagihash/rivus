package modelfile

import (
	"regexp"
	"strings"
	"testing"
)

// Some values of a file are judged only as they are turned into rules, and some only by the check of the whole rule set
// (model.Build): without them the file would load and take no effect, or another one. Each is said with the file, the
// line and the name, and no number of a rule of the set.
func TestValuesThatOnlyTheRuleSetRefuses(t *testing.T) {
	const moves = "entries:\n- function: a.F\n  moves: none\n"
	const record = "{package: \"a b\", versions: \"1.0.0\", checked_with: 1.0.0, how: snippets, on: 2026-01-01}"
	const library = "library: {module: a.com/m}\n"
	const wild = `"x.org/v*x/p.F": /v* is a whole path element (a /, a . or a ) comes after it), not a pattern for a part of one; write ` +
		"`/v*` only for the major version in a module path"
	const twice = "keep one of the two"
	numbered := regexp.MustCompile(`(sources|sinks|sanitizers|propagators|body_replaced_packages|body_replaced_types|verified_versions)\[|pack\.`)
	for _, c := range []struct {
		name string
		in   codeCase
		want string
	}{
		{"a /v* in a function that gives values", userModel("entries:\n- function: x.org/v*x/p.F\n  value_from: [{label: http.request, at: result}]\n"),
			"m.yaml:4: E-value: function: " + wild},
		{"a /v* in a function that moves values", userModel("entries:\n- function: a.F\n  moves: none\n- function: x.org/v*x/p.F\n  moves: none\n"),
			"m.yaml:6: E-value: function: " + wild},
		{"a /v* in a function with a check", bundledModel("entries:\n- function: x.org/v*x/p.F\n  moves: [{from: arg0, to: result}]\n  adds_check: [{label: checked.for_every_rule, at: result}]\n"),
			"bundled.yaml:4: E-value: function: " + wild},
		{"a /v* in a function that is a use", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg0}]\n- function: x.org/v*x/p.F\n  used_as: [{label: sql.statement, at: arg0}]\n"),
			"m.yaml:6: E-value: function: " + wild},
		{"a /v* in a function that only a rule names", codeCase{"r.yaml", oneRule(everySource, "{function: x.org/v*x/p.F, at: arg0}", "")},
			"r.yaml:2: E-value: function: " + wild},
		{"a /v* in a type", userModel("entries:\n- type: x.org/v*x/p.F\n  value_from: [{label: http.request, as: parameter}]\n"),
			"m.yaml:4: E-value: type: " + wild},
		{"a /v* in a field", userModel("entries:\n- field: x.org/v*x/p.F\n  value_from: [{label: http.request}]\n"),
			"m.yaml:4: E-value: field: " + wild},
		{"a /v* in a field that is a use", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg0}]\n- field: x.org/v*x/p.T.F\n  used_as: [{label: sql.statement, at: value}]\n"),
			"m.yaml:6: E-value: field: " + strings.Replace(wild, "p.F", "p.T.F", 1)},
		{"a module whose bodies are replaced", userModel("library: {module: a b}\nbodies: {default: replaced_by_rows, reason: r}\n" + moves),
			`m.yaml:3: E-value: library: "a b/..." is not the name of a package (no spaces, and no pattern other than a /... ending); write the name of the package`},
		{"a type whose bodies are replaced", userModel("bodies: {replaced_by_rows: [{type: NoDot}]}\n" + moves),
			`m.yaml:3: E-value: bodies.replaced_by_rows: "NoDot" is not the name of a type: write pkg.T (Go), package:name/file.dart#C (Dart) or crate::T (Rust); write the name of one type`},
		{"two types that are one", codeCase{"m.yaml", "model: a/b\nlanguage: rust\nbodies:\n  replaced_by_rows:\n  - {type: \"a-b::T\"}\n  - {type: \"a_b::T\"}\nentries: []\n"},
			`m.yaml:6: E-duplicate-row: type "a_b::T": is declared twice; ` + twice},
		{"the package of a record", bundledModel("checked:\n- " + record + "\n" + moves),
			`bundled.yaml:4: E-value: checked: "a b" is not the name of a package (no spaces, and no pattern other than a /... ending); write the name of one package`},
		{"a package that is recorded twice", bundledModel("checked:\n- {package: a, versions: \"1.0.0\", checked_with: 1.0.0, how: snippets, on: 2026-01-01}\n" +
			"- {package: a, versions: \"1.0.0\", checked_with: 1.0.0, how: snippets, on: 2026-01-01}\n" + moves),
			`bundled.yaml:5: E-duplicate-row: checked package "a": is recorded twice; ` + twice},
		{"the name of a pack", codeCase{"bundled.yaml", "model: a/Big\nlanguage: go\n" + library + moves},
			"bundled.yaml:1: E-value: model: \"Big\" is not a name (lower case letters, digits, - and _); end `model` with a name of lower case letters, digits, - and _"},
		{"a library of a pack that is no name", bundledModel("library: {module: a b}\n" + moves),
			`bundled.yaml:3: E-value: library: "a b" is not the name of one library; write the name of one library`},
		{"a library of a pack that is a pattern", bundledModel("library: {module: a.com/...}\n" + moves),
			`bundled.yaml:3: E-value: library: "a.com/..." is not the name of one library; write the name of one library`},
		{"a /v* in a library of a pack", bundledModel("library: {module: a.com/v*x}\n" + moves),
			"bundled.yaml:3: E-value: library: \"a.com/v*x\": /v* is a whole path element (a /, a . or a ) comes after it), not a pattern for a part of one; write `/v*` only for the major version in a module path"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := lower(t, c.in, c.in[len(c.in)-2], Options{})
			if err == nil || err.Error() != c.want || numbered.MatchString(err.Error()) {
				t.Errorf("error %v, want %s", err, c.want)
			}
		})
	}
}

// The values beside the refused ones load.
func TestValuesThatTheRuleSetTakes(t *testing.T) {
	const moves = "entries:\n- function: x.org/m/v*/p.F\n  moves: none\n"
	for name, in := range map[string]codeCase{
		"one major, and a library of a pack": bundledModel("library: {module: a.com/m/v*}\n" + moves),
		// the tree of the root covers the one of its majors, which is no name of a package and replaces nothing
		"a module that another one covers":                     userModel("library: {modules: [a.com/m, a.com/m/v*]}\nbodies: {default: replaced_by_rows, reason: r}\n" + moves),
		"a library that only a pack refuses, of a user's file": userModel("library: {module: a b}\n" + moves),
	} {
		if _, err := lower(t, in, in[0], Options{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
