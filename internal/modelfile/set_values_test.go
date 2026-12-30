package modelfile

import "testing"

// Some values of a file are not judged where the file is read, and only the check of the whole rule set refuses them
// (model.Build): without it they would load and take no effect, or another one.
func TestValuesThatOnlyTheRuleSetRefuses(t *testing.T) {
	const moves = "entries:\n- function: a.F\n  moves: none\n"
	const checked = "checked: [{package: \"a b\", versions: \"1.0.0\", checked_with: 1.0.0, how: snippets, on: 2026-01-01}]\n"
	const library = "library: {module: a.com/m}\n"
	const wild = `"x.org/v*x/p.F": /v* is a whole path element (a /, a . or a ) comes after it), not a pattern for a part of one`
	for _, c := range []struct {
		name string
		in   codeCase
		want string
	}{
		{"a /v* in a function that gives values", userModel("entries:\n- function: x.org/v*x/p.F\n  value_from: [{label: http.request, at: result}]\n"),
			"m.yaml: sources[0]: " + wild},
		{"a /v* in a function that moves values", userModel("entries:\n- function: x.org/v*x/p.F\n  moves: none\n"),
			"m.yaml: propagators[0]: " + wild},
		{"a /v* in a type", userModel("entries:\n- type: x.org/v*x/p.F\n  value_from: [{label: http.request, as: parameter}]\n"),
			"m.yaml: sources[0]: type: " + wild},
		{"a /v* in a field", userModel("entries:\n- field: x.org/v*x/p.F\n  value_from: [{label: http.request}]\n"),
			"m.yaml: sources[0]: field: " + wild},
		{"a module whose bodies are replaced", userModel("library: {module: a b}\nbodies: {default: replaced_by_rows, reason: r}\n" + moves),
			`m.yaml: body_replaced_packages[0]: "a b/..." is not the name of a package (no spaces, and no pattern other than a /... ending)`},
		{"a type whose bodies are replaced", userModel("bodies: {replaced_by_rows: [{type: NoDot}]}\n" + moves),
			`m.yaml: body_replaced_types[0]: "NoDot" is not the name of a type: write pkg.T (Go), package:name/file.dart#C (Dart) or crate::T (Rust)`},
		{"the package of a record", bundledModel(checked + moves),
			`bundled.yaml: verified_versions[0]: "a b" is not the name of a package (no spaces, and no pattern other than a /... ending)`},
		{"the name of a pack", codeCase{"bundled.yaml", "model: a/Big\nlanguage: go\n" + library + moves},
			`bundled.yaml: pack.name: "Big" is not a name (lower case letters, digits, - and _)`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := lower(t, c.in, c.in[0], Options{}); err == nil || err.Error() != c.want {
				t.Errorf("error %v, want %s", err, c.want)
			}
		})
	}
}
